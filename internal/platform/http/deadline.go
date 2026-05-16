package http

import (
	"context"
	"net/http"
	"time"
)

func DeadlineMiddleware(deadline time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			deadlineTime := time.Now().Add(deadline)
			ctx, cancel := context.WithDeadline(r.Context(), deadlineTime)
			defer cancel()

			r = r.WithContext(ctx)
			next.ServeHTTP(w, r)
		})
	}
}
