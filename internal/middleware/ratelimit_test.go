package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"ibuddy/internal/ratelimit"
)

func TestRateLimit_AllowsUnderLimit(t *testing.T) {
	limiter := ratelimit.NewInMemory(2, time.Hour)
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusOK) })

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.RemoteAddr = "1.2.3.4:5555"
	rec := httptest.NewRecorder()

	RateLimit(limiter, 900)(next).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.True(t, called)
}

func TestRateLimit_BlocksOverLimit(t *testing.T) {
	limiter := ratelimit.NewInMemory(1, time.Hour)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	makeReq := func() *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
		req.RemoteAddr = "1.2.3.4:5555"
		return req
	}

	rec1 := httptest.NewRecorder()
	RateLimit(limiter, 900)(next).ServeHTTP(rec1, makeReq())
	assert.Equal(t, http.StatusOK, rec1.Code)

	rec2 := httptest.NewRecorder()
	RateLimit(limiter, 900)(next).ServeHTTP(rec2, makeReq())
	assert.Equal(t, http.StatusTooManyRequests, rec2.Code)
	assert.Equal(t, "900", rec2.Header().Get("Retry-After"))
}

func TestRateLimit_TracksIPsIndependently(t *testing.T) {
	limiter := ratelimit.NewInMemory(1, time.Hour)
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })

	req1 := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req1.RemoteAddr = "1.1.1.1:1"
	rec1 := httptest.NewRecorder()
	RateLimit(limiter, 900)(next).ServeHTTP(rec1, req1)
	assert.Equal(t, http.StatusOK, rec1.Code)

	req2 := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req2.RemoteAddr = "2.2.2.2:1"
	rec2 := httptest.NewRecorder()
	RateLimit(limiter, 900)(next).ServeHTTP(rec2, req2)
	assert.Equal(t, http.StatusOK, rec2.Code, "a different IP should not be affected by the first IP's limit")
}

type failingLimiter struct{}

func (failingLimiter) Allow(ctx context.Context, key string) (bool, error) {
	return false, errors.New("redis unreachable")
}

func TestRateLimit_FailsOpenOnLimiterError(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { called = true; w.WriteHeader(http.StatusOK) })

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	rec := httptest.NewRecorder()

	RateLimit(failingLimiter{}, 900)(next).ServeHTTP(rec, req)

	assert.True(t, called, "a limiter error should fail open, not block the request")
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestClientIP_UsesLastForwardedForEntry(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", "attacker-spoofed, 10.0.0.5")

	assert.Equal(t, "10.0.0.5", clientIP(req))
}

func TestClientIP_SingleForwardedForEntry(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Forwarded-For", "10.0.0.5")

	assert.Equal(t, "10.0.0.5", clientIP(req))
}

func TestClientIP_FallsBackToRemoteAddr(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "9.8.7.6:1234"

	assert.Equal(t, "9.8.7.6", clientIP(req))
}

func TestClientIP_RemoteAddrWithoutPort(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "not-a-host-port"

	assert.Equal(t, "not-a-host-port", clientIP(req))
}
