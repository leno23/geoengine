package http

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	mu      sync.RWMutex
	clients map[string]*client
	limit   int
	window  time.Duration
}

type client struct {
	count    int
	resetAt  time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		clients: make(map[string]*client),
		limit:   limit,
		window:  window,
	}
}

func (rl *RateLimiter) Handler() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			if !rl.allow(ip) {
				w.Header().Set("Retry-After", "60")
				http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (rl *RateLimiter) allow(ip string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	c, exists := rl.clients[ip]
	if !exists || time.Now().After(c.resetAt) {
		rl.clients[ip] = &client{count: 1, resetAt: time.Now().Add(rl.window)}
		return true
	}

	if c.count >= rl.limit {
		return false
	}

	c.count++
	return true
}
