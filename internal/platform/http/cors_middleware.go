package http

import (
	"net/http"
	"strings"
)

type CORSMiddleware struct {
	allowedOrigins []string
	allowedMethods []string
	allowedHeaders []string
	maxAge         int
}

func NewCORSMiddleware(origins []string) *CORSMiddleware {
	return &CORSMiddleware{
		allowedOrigins: origins,
		allowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		allowedHeaders: []string{"Content-Type", "Authorization", "X-Request-ID"},
		maxAge:         86400,
	}
}

func (cm *CORSMiddleware) isAllowed(origin string) bool {
	for _, o := range cm.allowedOrigins {
		if o == "*" || o == origin {
			return true
		}
	}
	return false
}

func (cm *CORSMiddleware) Handler() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if origin == "" {
				next.ServeHTTP(w, r)
				return
			}

			if !cm.isAllowed(origin) {
				http.Error(w, "origin not allowed", http.StatusForbidden)
				return
			}

			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", strings.Join(cm.allowedMethods, ", "))
			w.Header().Set("Access-Control-Allow-Headers", strings.Join(cm.allowedHeaders, ", "))
			w.Header().Set("Access-Control-Max-Age", string(rune(cm.maxAge)))

			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
