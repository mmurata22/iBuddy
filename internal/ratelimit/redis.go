package ratelimit

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// slidingWindowScript evicts entries older than the window, counts what's
// left, and - if under limit - records this attempt, all atomically. It has
// to be a Lua script rather than separate calls: without atomicity, two
// concurrent requests could both read a count under the limit and both get
// admitted, letting the caller exceed it.
const slidingWindowScript = `
local key = KEYS[1]
local member = ARGV[1]
local now_ms = tonumber(ARGV[2])
local window_ms = tonumber(ARGV[3])
local limit = tonumber(ARGV[4])

redis.call('ZREMRANGEBYSCORE', key, '-inf', now_ms - window_ms)

local count = redis.call('ZCARD', key)
if count >= limit then
	return 0
end

redis.call('ZADD', key, now_ms, member)
redis.call('PEXPIRE', key, window_ms)

return 1
`

type RedisLimiter struct {
	client *redis.Client
	limit  int
	window time.Duration
	seq    atomic.Int64
}

func NewRedisLimiter(client *redis.Client, limit int, window time.Duration) *RedisLimiter {
	return &RedisLimiter{client: client, limit: limit, window: window}
}

func (l *RedisLimiter) Allow(ctx context.Context, key string) (bool, error) {
	now := time.Now().UnixMilli()
	// A per-process counter plus the timestamp guarantees a unique sorted-set
	// member even for two attempts landing in the same millisecond.
	member := fmt.Sprintf("%d-%d", now, l.seq.Add(1))

	res, err := l.client.Eval(ctx, slidingWindowScript, []string{key}, member, now, l.window.Milliseconds(), l.limit).Result()
	if err != nil {
		return false, err
	}

	allowed, ok := res.(int64)
	if !ok {
		return false, fmt.Errorf("ratelimit: unexpected script result type %T", res)
	}
	return allowed == 1, nil
}
