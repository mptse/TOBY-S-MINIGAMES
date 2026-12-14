package middleware

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/response"
)

const maxRateLimitKeys = 4096

type rateLimitEntry struct {
	startedAt time.Time
	requests  int
}

type fixedWindowLimiter struct {
	limit   int
	window  time.Duration
	entries map[string]rateLimitEntry
	mu      sync.Mutex
}

func newFixedWindowLimiter(limit int, window time.Duration) *fixedWindowLimiter {
	return &fixedWindowLimiter{
		limit:   limit,
		window:  window,
		entries: make(map[string]rateLimitEntry),
	}
}

func (l *fixedWindowLimiter) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, exists := l.entries[key]
	if exists && now.Sub(entry.startedAt) < l.window {
		if entry.requests >= l.limit {
			return false, l.window - now.Sub(entry.startedAt)
		}
		entry.requests++
		l.entries[key] = entry
		return true, 0
	}

	if !exists && len(l.entries) >= maxRateLimitKeys {
		for candidate, current := range l.entries {
			if now.Sub(current.startedAt) >= l.window {
				delete(l.entries, candidate)
			}
		}
		if len(l.entries) >= maxRateLimitKeys {
			return false, l.window
		}
	}

	l.entries[key] = rateLimitEntry{startedAt: now, requests: 1}
	return true, 0
}

// NewRateLimitMiddleware limita solicitudes por identidad autenticada e IP del cliente.
func NewRateLimitMiddleware(limit int, window time.Duration) gin.HandlerFunc {
	if limit < 1 || window <= 0 {
		panic("rate limit and window must be positive")
	}
	limiter := newFixedWindowLimiter(limit, window)

	return func(c *gin.Context) {
		key := c.RemoteIP()
		if claims, ok := GetClaims(c); ok {
			key = claims.Subject + "|" + key
		}
		allowed, retryAfter := limiter.allow(key, time.Now())
		if !allowed {
			seconds := int(retryAfter.Round(time.Second).Seconds())
			if seconds < 1 {
				seconds = 1
			}
			c.Header("Retry-After", strconv.Itoa(seconds))
			response.Error(c, appErrors.TooManyRequests(fmt.Sprintf("too many requests; retry in %d seconds", seconds)))
			c.Abort()
			return
		}
		c.Next()
	}
}
