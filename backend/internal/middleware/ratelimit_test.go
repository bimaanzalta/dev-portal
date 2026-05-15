package middleware_test

import (
	"testing"
	"time"

	"github.com/dev-portal/backend/internal/middleware"
)

func TestRateLimiter_AllowsUpToLimit(t *testing.T) {
	rl := middleware.NewRateLimiter(3, time.Minute)
	key := "1.2.3.4:my-project"
	for i := 0; i < 3; i++ {
		if !rl.Allow(key) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if rl.Allow(key) {
		t.Fatal("request beyond limit should be denied")
	}
}

func TestRateLimiter_DifferentKeysAreIndependent(t *testing.T) {
	rl := middleware.NewRateLimiter(1, time.Minute)
	if !rl.Allow("a:proj") {
		t.Fatal("first request for key A should be allowed")
	}
	if !rl.Allow("b:proj") {
		t.Fatal("first request for key B should be allowed (different key)")
	}
}
