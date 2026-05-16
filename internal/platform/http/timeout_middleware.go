package http

import (
	"context"
	"net/http"
	"time"
)

type TimeoutMiddleware struct {
	defaultTimeout time.Duration
	endpointTimeouts map[string]time.Duration
}

func NewTimeoutMiddleware(defaultTimeout time.Duration) *TimeoutMiddleware {
	return &TimeoutMiddleware{
		defaultTimeout: defaultTimeout,
		endpointTimeouts: make(map[string]time.Duration),
	}
}

func (tm *TimeoutMiddleware) SetEndpointTimeout(path string, timeout time.Duration) {
	tm.endpointTimeouts[path] = timeout
}

func (tm *TimeoutMiddleware) Handler() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			timeout := tm.defaultTimeout
			if t, ok := tm.endpointTimeouts[r.URL.Path]; ok {
				timeout = t
			}

			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			r = r.WithContext(ctx)

			done := make(chan struct{})
			go func() {
				next.ServeHTTP(w, r)
				close(done)
			}()

			select {
			case <-done:
			case <-ctx.Done():
				http.Error(w, "request timeout", http.StatusGatewayTimeout)
			}
		})
	}
}
