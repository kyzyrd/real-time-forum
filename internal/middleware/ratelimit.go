package middleware

import (
	"fmt"
	"forum/internal/models"
	"forum/internal/web"
	"net"
	"net/http"
	"sync"
	"time"
)

//--------------------------------------------------------------------------------------|

const (
	RateLimitCleanupInterval = 5 * time.Minute
	VisitorExpiration        = 10 * time.Minute
)

type RateLimiter struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
	rate     int
	window   time.Duration
}

type visitor struct {
	windowStart time.Time
	count       int
}

//--------------------------------------------------------------------------------------|

func NewRateLimiter(requestsPerMinute int) *RateLimiter {
	rl := &RateLimiter{
		visitors: make(map[string]*visitor),
		rate:     requestsPerMinute,
		window:   time.Minute,
	}

	// Clean up old visitors periodically
	go rl.cleanupVisitors()

	return rl
}

//--------------------------------------------------------------------------------------|

// Limit is a middleware that enforces rate limiting
func (rl *RateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Skip rate limiting for static files
		if len(r.URL.Path) >= 8 && r.URL.Path[:8] == "/static/" {
			next.ServeHTTP(w, r)
			return
		}

		// Identify by UserID if authenticated, otherwise by IP
		key := getIP(r)
		identity := models.GetIdentity(r.Context())
		if identity.ID > 0 {
			key = fmt.Sprintf("user:%d", identity.ID)
		}

		rl.mu.Lock()
		v, exists := rl.visitors[key]
		now := time.Now()

		if !exists {
			v = &visitor{
				windowStart: now,
				count:       1,
			}
			rl.visitors[key] = v
			rl.mu.Unlock()

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.rate))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", rl.rate-1))

			next.ServeHTTP(w, r)
			return
		}

		// Reset count if window has passed
		if now.Sub(v.windowStart) > rl.window {
			v.count = 1
			v.windowStart = now
			rl.mu.Unlock()

			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.rate))
			w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", rl.rate-1))

			next.ServeHTTP(w, r)
			return
		}

		// Check if rate limit exceeded
		if v.count >= rl.rate {
			rl.mu.Unlock()
			w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.rate))
			w.Header().Set("X-RateLimit-Remaining", "0")
			web.JSONResponse(w, http.StatusTooManyRequests, map[string]string{"error": "Rate limit exceeded. Please try again later."})
			return
		}

		v.count++
		rl.mu.Unlock()

		w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rl.rate))
		w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", rl.rate-v.count))

		next.ServeHTTP(w, r)
	})
}

//--------------------------------------------------------------------------------------|

// cleanupVisitors removes old visitor entries
func (rl *RateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(RateLimitCleanupInterval)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		for key, v := range rl.visitors {
			if time.Since(v.windowStart) > VisitorExpiration {
				delete(rl.visitors, key)
			}
		}
		rl.mu.Unlock()
	}
}

//--------------------------------------------------------------------------------------|

// getIP extracts the client IP address from the request
func getIP(r *http.Request) string {
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}

	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
