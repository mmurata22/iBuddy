package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestInMemory_AllowsUpToLimitThenDenies(t *testing.T) {
	limiter := NewInMemory(3, time.Hour)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		allowed, err := limiter.Allow(ctx, "1.2.3.4")
		if err != nil {
			t.Fatalf("Allow: %v", err)
		}
		if !allowed {
			t.Fatalf("attempt %d: expected allowed", i+1)
		}
	}

	allowed, err := limiter.Allow(ctx, "1.2.3.4")
	if err != nil {
		t.Fatalf("Allow: %v", err)
	}
	if allowed {
		t.Fatal("4th attempt should have been denied")
	}
}

func TestInMemory_TracksKeysIndependently(t *testing.T) {
	limiter := NewInMemory(1, time.Hour)
	ctx := context.Background()

	if allowed, _ := limiter.Allow(ctx, "1.1.1.1"); !allowed {
		t.Fatal("expected first IP's first attempt to be allowed")
	}
	if allowed, _ := limiter.Allow(ctx, "1.1.1.1"); allowed {
		t.Fatal("expected first IP's second attempt to be denied")
	}
	if allowed, _ := limiter.Allow(ctx, "2.2.2.2"); !allowed {
		t.Fatal("expected second IP's first attempt to be allowed, independent of first IP")
	}
}

func TestInMemory_WindowSlidesOpenOverTime(t *testing.T) {
	limiter := NewInMemory(1, 50*time.Millisecond)
	ctx := context.Background()

	if allowed, _ := limiter.Allow(ctx, "1.2.3.4"); !allowed {
		t.Fatal("expected first attempt to be allowed")
	}
	if allowed, _ := limiter.Allow(ctx, "1.2.3.4"); allowed {
		t.Fatal("expected second attempt inside the window to be denied")
	}

	time.Sleep(60 * time.Millisecond)

	if allowed, _ := limiter.Allow(ctx, "1.2.3.4"); !allowed {
		t.Fatal("expected attempt after window elapsed to be allowed again")
	}
}
