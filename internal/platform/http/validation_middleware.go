package http

import (
	"encoding/json"
	"net/http"
)

type ValidationMiddleware struct{}

func NewValidationMiddleware() *ValidationMiddleware {
	return &ValidationMiddleware{}
}

func (vm *ValidationMiddleware) Handler() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > 10*1024*1024 {
				http.Error(w, "request too large", http.StatusBadRequest)
				return
			}
			if r.Method == "POST" || r.Method == "PUT" {
				ct := r.Header.Get("Content-Type")
				if ct != "" && ct != "application/json" {
					http.Error(w, "unsupported content type", http.StatusBadRequest)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func WriteJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
