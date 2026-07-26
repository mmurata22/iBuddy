package cache

import (
	"context"
	"sync"
	"time"
)

// InMemory is a Cache implementation backed by a plain map - a drop-in
// replacement for RedisCache in tests or local dev without Redis.
type InMemory struct {
	mu    sync.Mutex
	items map[string]memoryItem
}

type memoryItem struct {
	value   []byte
	expires time.Time
}

func NewInMemory() *InMemory {
	return &InMemory{items: make(map[string]memoryItem)}
}

func (c *InMemory) Get(ctx context.Context, key string) ([]byte, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, ok := c.items[key]
	if !ok {
		return nil, false, nil
	}
	if time.Now().After(item.expires) {
		delete(c.items, key)
		return nil, false, nil
	}
	return item.value, true, nil
}

func (c *InMemory) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = memoryItem{value: value, expires: time.Now().Add(ttl)}
	return nil
}

func (c *InMemory) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
	return nil
}
