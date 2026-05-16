package http

import (
	"encoding/json"
	"net/http"
)

type ProbeHandler struct {
	ready bool
}

func NewProbeHandler() *ProbeHandler {
	return &ProbeHandler{ready: true}
}

func (h *ProbeHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
	})
}

func (h *ProbeHandler) Ready(w http.ResponseWriter, r *http.Request) {
	if !h.ready {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *ProbeHandler) SetReady(ready bool) {
	h.ready = ready
}
