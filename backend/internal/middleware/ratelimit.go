package middleware

import (
	"sync"
	"time"

	"github.com/dev-portal/backend/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type rateLimitEntry struct {
	timestamps []time.Time
	mu         sync.Mutex
}

type RateLimiter struct {
	mu      sync.Mutex
	entries map[string]*rateLimitEntry
	limit   int
	window  time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		entries: make(map[string]*rateLimitEntry),
		limit:   limit,
		window:  window,
	}
	go rl.cleanup()
	return rl
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	entry, ok := rl.entries[key]
	if !ok {
		entry = &rateLimitEntry{}
		rl.entries[key] = entry
	}
	rl.mu.Unlock()

	entry.mu.Lock()
	defer entry.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	// Remove expired timestamps
	valid := entry.timestamps[:0]
	for _, t := range entry.timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	entry.timestamps = valid

	if len(entry.timestamps) >= rl.limit {
		return false
	}
	entry.timestamps = append(entry.timestamps, now)
	return true
}

// cleanup removes stale keys every 15 minutes to prevent unbounded memory growth.
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(15 * time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		cutoff := time.Now().Add(-rl.window)
		rl.mu.Lock()
		for key, entry := range rl.entries {
			entry.mu.Lock()
			hasRecent := false
			for _, t := range entry.timestamps {
				if t.After(cutoff) {
					hasRecent = true
					break
				}
			}
			entry.mu.Unlock()
			if !hasRecent {
				delete(rl.entries, key)
			}
		}
		rl.mu.Unlock()
	}
}

// PublicRateLimit returns a middleware that limits requests per IP+slug combination.
// limit = max requests, window = rolling time window.
func PublicRateLimit(rl *RateLimiter) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		slug := c.Param("slug")
		key := ip + ":" + slug

		if !rl.Allow(key) {
			response.Error(c, 429, "Too many submissions. Please wait before trying again.", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}
