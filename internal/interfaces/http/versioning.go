package http

import (
	"net/http"
	"strings"
)

func VersionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		version := extractVersion(r)
		if version == "" {
			version = "v1"
		}
		r.Header.Set("X-API-Version", version)
		next.ServeHTTP(w, r)
	})
}

func extractVersion(r *http.Request) string {
	if v := r.Header.Get("X-API-Version"); v != "" {
		return v
	}

	path := r.URL.Path
	if strings.HasPrefix(path, "/v2/") {
		return "v2"
	}
	if strings.HasPrefix(path, "/v1/") {
		return "v1"
	}
	return ""
}
