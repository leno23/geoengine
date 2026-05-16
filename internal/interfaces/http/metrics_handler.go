package http

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

type Metrics struct {
	RequestCount   atomic.Int64
	ErrorCount     atomic.Int64
	ActiveRequests atomic.Int64
	AvgLatencyMs   atomic.Float64
}

type MetricsHandler struct {
	metrics *Metrics
}

func NewMetricsHandler() *MetricsHandler {
	return &MetricsHandler{metrics: &Metrics{}}
}

func (h *MetricsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"request_count":   h.metrics.RequestCount.Load(),
		"error_count":     h.metrics.ErrorCount.Load(),
		"active_requests": h.metrics.ActiveRequests.Load(),
		"avg_latency_ms":  h.metrics.AvgLatencyMs.Load(),
	})
}

func (h *MetricsHandler) RecordRequest() {
	h.metrics.RequestCount.Add(1)
}

func (h *MetricsHandler) RecordError() {
	h.metrics.ErrorCount.Add(1)
}

func (h *MetricsHandler) RecordLatency(ms float64) {
	h.metrics.AvgLatencyMs.Store(ms)
}
