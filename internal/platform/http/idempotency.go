package http

import (
	"net/http"
	"sync"
	"time"
)

type IdempotencyStore struct {
	mu       sync.RWMutex
	requests map[string]*idempotentResponse
	ttl      time.Duration
}

type idempotentResponse struct {
	statusCode int
	body       []byte
	headers    map[string]string
	createdAt  time.Time
}

func NewIdempotencyStore(ttl time.Duration) *IdempotencyStore {
	return &IdempotencyStore{
		requests: make(map[string]*idempotentResponse),
		ttl:      ttl,
	}
}

func (s *IdempotencyStore) Get(key string) (*idempotentResponse, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	resp, ok := s.requests[key]
	if !ok || time.Since(resp.createdAt) > s.ttl {
		return nil, false
	}
	return resp, true
}

func (s *IdempotencyStore) Set(key string, resp *idempotentResponse) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests[key] = resp
}

func (s *IdempotencyStore) Cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for k, v := range s.requests {
		if now.Sub(v.createdAt) > s.ttl {
			delete(s.requests, k)
		}
	}
}

func IdempotencyMiddleware(store *IdempotencyStore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" {
				next.ServeHTTP(w, r)
				return
			}

			key := r.Header.Get("Idempotency-Key")
			if key == "" {
				next.ServeHTTP(w, r)
				return
			}

			if resp, ok := store.Get(key); ok {
				for k, v := range resp.headers {
					w.Header().Set(k, v)
				}
				w.WriteHeader(resp.statusCode)
				w.Write(resp.body)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
