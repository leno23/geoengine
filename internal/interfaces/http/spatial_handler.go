package http

import (
"net/http"

"github.com/tidwall/geoengine/internal/application"
"github.com/tidwall/geoengine/internal/platform/event"
"github.com/tidwall/geoengine/internal/platform/logger"
)

// SpatialHandler exposes geospatial operations over HTTP.
type SpatialHandler struct {
queries   *application.SpatialQueryService
ingestion *application.IngestionService
datasets  *application.DatasetService
hooks     *application.HookService
events    *event.Hub
log       logger.Logger
}

// RouteOptions configures route registration.
type RouteOptions struct {
EnableLegacy bool
EnableHooks  bool
EnableStream bool
}

// NewSpatialHandler constructs the HTTP adapter.
func NewSpatialHandler(
queries *application.SpatialQueryService,
ingestion *application.IngestionService,
datasets *application.DatasetService,
hooks *application.HookService,
events *event.Hub,
log logger.Logger,
) *SpatialHandler {
return &SpatialHandler{
queries:   queries,
ingestion: ingestion,
datasets:  datasets,
hooks:     hooks,
events:    events,
log:       log.WithComponent("http_handler"),
}
}

// RegisterRoutes mounts endpoints on the provided mux.
func (h *SpatialHandler) RegisterRoutes(mux *http.ServeMux, options RouteOptions) {
mux.HandleFunc("/v1/spatial/nearby", h.withRequestID(h.handleNearby))
mux.HandleFunc("/v1/spatial/bbox", h.withRequestID(h.handleBoundingBox))
mux.HandleFunc("/v1/spatial/within", h.withRequestID(h.handlePolygon))
mux.HandleFunc("/v1/spatial/nearest", h.withRequestID(h.handleNearest))
mux.HandleFunc("/v1/spatial/entities", h.withRequestID(h.handleIngestEntity))
mux.HandleFunc("/v1/spatial/entities/", h.withRequestID(h.handleEntityByID))
mux.HandleFunc("/v1/datasets", h.withRequestID(h.handleDatasets))
mux.HandleFunc("/v1/datasets/", h.withRequestID(h.handleDatasetByID))
mux.HandleFunc("/v1/admin/index/stats", h.withRequestID(h.handleIndexStats))

if options.EnableHooks {
mux.HandleFunc("/v1/admin/hooks", h.withRequestID(h.handleHooks))
mux.HandleFunc("/v1/admin/hooks/", h.withRequestID(h.handleHookByID))
}
if options.EnableStream {
mux.HandleFunc("/v1/stream/ingest", h.withRequestID(h.handleIngestStream))
}

mux.HandleFunc("/health", h.withRequestID(h.handleHealth))
mux.HandleFunc("/ready", h.withRequestID(h.handleReady))

if options.EnableLegacy {
mux.HandleFunc("/nearby", h.withRequestID(h.handleLegacyNearby))
}
}
