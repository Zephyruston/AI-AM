package auth

import (
	"testing"
	"time"
)

func TestLoginLimiterWindowAndLimit(t *testing.T) {
	limiter := newLoginLimiter()
	now := time.Now()
	for attempt := 0; attempt < limiter.limit; attempt++ {
		if !limiter.Allow("ip|user", now) {
			t.Fatalf("attempt %d should be allowed", attempt)
		}
		limiter.Failure("ip|user", now)
	}
	if limiter.Allow("ip|user", now) {
		t.Fatal("expected rate limit after repeated failures")
	}
	if !limiter.Allow("ip|user", now.Add(limiter.window+time.Second)) {
		t.Fatal("expected limiter to reset after window")
	}
}
