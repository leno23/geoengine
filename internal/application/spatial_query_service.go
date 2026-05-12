package application

import (
	"context"
	"time"

"github.com/tidwall/geoengine/internal/domain"
platformerrors "github.com/tidwall/geoengine/internal/platform/errors"
"github.com/tidwall/geoengine/internal/platform/logger"
"github.com/tidwall/geoengine/internal/platform/metrics"
"github.com/tidwall/geoengine/internal/platform/validator"
)

// SpatialQueryService orchestrates geospatial retrieval operations.
type SpatialQueryService struct {
repo      domain.SpatialRepository
index     domain.IndexEngine
validator *validator.SpatialValidator
log       logger.Logger
now       func() time.Time
}

// NewSpatialQueryService constructs the service with its dependencies.
func NewSpatialQueryService(
repo domain.SpatialRepository,
index domain.IndexEngine,
log logger.Logger,
) *SpatialQueryService {
return &SpatialQueryService{
repo:      repo,
index:     index,
validator: validator.NewSpatialValidator(),
log:       log.WithComponent("spatial_query_service"),
now:       time.Now,
}
}

// NearbyRequest encapsulates parameters for proximity queries.
type NearbyRequest struct {
Latitude       float64
Longitude      float64
AltitudeMeters *float64
RadiusKM       float64
Use3D          bool
Filter         QueryFilter
}

// BoundingBoxRequest encapsulates parameters for bounding box queries.
type BoundingBoxRequest struct {
MinLatitude  float64
MinLongitude float64
MaxLatitude  float64
MaxLongitude float64
Filter       QueryFilter
}

// PolygonRequest encapsulates parameters for polygon queries.
type PolygonRequest struct {
Vertices []domain.Coordinate
Filter   QueryFilter
}

// NearestRequest encapsulates parameters for nearest-neighbor queries.
type NearestRequest struct {
Latitude       float64
Longitude      float64
AltitudeMeters *float64
Use3D          bool
Filter         QueryFilter
}

// ExecuteNearby performs a radius-based entity lookup with validation.
func (s *SpatialQueryService) ExecuteNearby(ctx context.Context, req NearbyRequest) (*QueryResponse, error) {
start := s.now()
status := "success"
defer func() {
metrics.QueryDuration.WithLabelValues("nearby", status).Observe(time.Since(start).Seconds())
}()

if err := s.validator.ValidateCoordinates(req.Latitude, req.Longitude); err != nil {
status = "error"
s.log.Warn("invalid coordinates in nearby query", "error", err)
return nil, platformerrors.NewValidation("coordinate validation failed", err)
}
if err := s.validator.ValidateRadius(req.RadiusKM); err != nil {
status = "error"
return nil, platformerrors.NewValidation("radius validation failed", err)
}
filter, err := s.normalizeFilter(req.Filter)
if err != nil {
status = "error"
return nil, err
}

query := domain.IndexQuery{
Mode:           domain.IndexModeRadius,
Center:         domain.Coordinate{Latitude: req.Latitude, Longitude: req.Longitude},
RadiusKM:       req.RadiusKM,
AltitudeMeters: req.AltitudeMeters,
Use3D:          req.Use3D,
Limit:          filter.Limit,
}

matches, err := s.index.Search(query)
if err != nil {
status = "error"
s.log.Error("index search failed", "error", err)
return nil, platformerrors.NewInternal("spatial index search error", err)
}

results := s.materialize(ctx, matches, filter)
response := s.buildResponse(results, start, true)
s.log.Info("nearby query complete", "matched", response.Total, "duration", response.QueryTime)
return response, nil
}

// ExecuteBoundingBox performs a bounding box lookup.
func (s *SpatialQueryService) ExecuteBoundingBox(ctx context.Context, req BoundingBoxRequest) (*QueryResponse, error) {
start := s.now()
status := "success"
defer func() {
metrics.QueryDuration.WithLabelValues("bbox", status).Observe(time.Since(start).Seconds())
}()

if err := s.validator.ValidateCoordinates(req.MinLatitude, req.MinLongitude); err != nil {
status = "error"
return nil, platformerrors.NewValidation("min coordinate validation failed", err)
}
if err := s.validator.ValidateCoordinates(req.MaxLatitude, req.MaxLongitude); err != nil {
status = "error"
return nil, platformerrors.NewValidation("max coordinate validation failed", err)
}
if req.MinLatitude > req.MaxLatitude || req.MinLongitude > req.MaxLongitude {
status = "error"
return nil, platformerrors.NewValidation("bounding box coordinates inverted", nil)
}
filter, err := s.normalizeFilter(req.Filter)
if err != nil {
status = "error"
return nil, err
}

query := domain.IndexQuery{
Mode: domain.IndexModeBoundingBox,
BoundingBox: &domain.BoundingBox{
Min: domain.Coordinate{Latitude: req.MinLatitude, Longitude: req.MinLongitude},
Max: domain.Coordinate{Latitude: req.MaxLatitude, Longitude: req.MaxLongitude},
},
Limit: filter.Limit,
}

matches, err := s.index.Search(query)
if err != nil {
status = "error"
s.log.Error("index bounding box failed", "error", err)
return nil, platformerrors.NewInternal("bounding box search failed", err)
}

results := s.materialize(ctx, matches, filter)
response := s.buildResponse(results, start, true)
s.log.Info("bounding box query complete", "matched", response.Total, "duration", response.QueryTime)
return response, nil
}

// ExecuteWithinPolygon performs a polygon containment lookup.
func (s *SpatialQueryService) ExecuteWithinPolygon(ctx context.Context, req PolygonRequest) (*QueryResponse, error) {
start := s.now()
status := "success"
defer func() {
metrics.QueryDuration.WithLabelValues("within", status).Observe(time.Since(start).Seconds())
}()

polygon, err := s.normalizePolygon(req.Vertices)
if err != nil {
status = "error"
return nil, err
}
filter, err := s.normalizeFilter(req.Filter)
if err != nil {
status = "error"
return nil, err
}

query := domain.IndexQuery{
Mode:    domain.IndexModePolygon,
Polygon: polygon,
Limit:   filter.Limit,
}

matches, err := s.index.Search(query)
if err != nil {
status = "error"
s.log.Error("index polygon failed", "error", err)
return nil, platformerrors.NewInternal("polygon search failed", err)
}

results := s.materialize(ctx, matches, filter)
response := s.buildResponse(results, start, true)
s.log.Info("polygon query complete", "matched", response.Total, "duration", response.QueryTime)
return response, nil
}

// ExecuteNearest performs a nearest-neighbor lookup with ranking.
func (s *SpatialQueryService) ExecuteNearest(ctx context.Context, req NearestRequest) (*QueryResponse, error) {
start := s.now()
status := "success"
defer func() {
metrics.QueryDuration.WithLabelValues("nearest", status).Observe(time.Since(start).Seconds())
}()

if err := s.validator.ValidateCoordinates(req.Latitude, req.Longitude); err != nil {
status = "error"
return nil, platformerrors.NewValidation("coordinate validation failed", err)
}
filter, err := s.normalizeFilter(req.Filter)
if err != nil {
status = "error"
return nil, err
}

query := domain.IndexQuery{
Mode:           domain.IndexModeNearest,
Center:         domain.Coordinate{Latitude: req.Latitude, Longitude: req.Longitude},
AltitudeMeters: req.AltitudeMeters,
Use3D:          req.Use3D,
Limit:          clampLimit(filter.Limit, 10000),
}

matches, err := s.index.Search(query)
if err != nil {
status = "error"
s.log.Error("index nearest failed", "error", err)
return nil, platformerrors.NewInternal("nearest search failed", err)
}

results := s.materialize(ctx, matches, filter)
response := s.buildResponse(results, start, true)
s.log.Info("nearest query complete", "matched", response.Total, "duration", response.QueryTime)
return response, nil
}

func (s *SpatialQueryService) normalizeFilter(filter QueryFilter) (QueryFilter, error) {
filter.Limit = clampLimit(filter.Limit, 10000)
if err := s.validator.ValidateAltitudeRange(filter.Altitude.Min, filter.Altitude.Max); err != nil {
return QueryFilter{}, platformerrors.NewValidation("altitude filter invalid", err)
}
if err := s.validator.ValidateTimeWindow(filter.Window.Start, filter.Window.End); err != nil {
return QueryFilter{}, platformerrors.NewValidation("time window invalid", err)
}
return filter, nil
}

func (s *SpatialQueryService) materialize(ctx context.Context, matches []domain.IndexMatch, filter QueryFilter) []QueryMatch {
limit := clampLimit(filter.Limit, 10000)
if limit <= 0 {
limit = 1000
}
results := make([]QueryMatch, 0, limit)
for _, match := range matches {
entity, err := s.repo.Retrieve(ctx, match.ID)
if err != nil {
s.log.Warn("entity retrieval failed during query", "id", match.ID, "error", err)
continue
}
if !s.matchesFilter(entity, filter) {
continue
}
results = append(results, QueryMatch{Entity: *entity, DistanceKM: match.DistanceKM})
if len(results) >= limit {
break
}
}
return results
}

func (s *SpatialQueryService) matchesFilter(entity *domain.SpatialEntity, filter QueryFilter) bool {
now := s.now().UTC()
if filter.Dataset != "" && entity.Dataset != filter.Dataset {
return false
}
if !filter.IncludeExpired && entity.IsExpired(now) {
return false
}

timestamp := entity.UpdatedAt
if timestamp.IsZero() {
timestamp = entity.CreatedAt
}
if filter.Window.Start != nil && timestamp.Before(*filter.Window.Start) {
return false
}
if filter.Window.End != nil && timestamp.After(*filter.Window.End) {
return false
}
if filter.Altitude.Min != nil && entity.Altitude < *filter.Altitude.Min {
return false
}
if filter.Altitude.Max != nil && entity.Altitude > *filter.Altitude.Max {
return false
}
return true
}

func (s *SpatialQueryService) normalizePolygon(vertices []domain.Coordinate) ([]domain.Coordinate, error) {
if len(vertices) < 3 {
return nil, platformerrors.NewValidation("polygon requires at least 3 vertices", nil)
}
cleaned := make([]domain.Coordinate, 0, len(vertices)+1)
for _, v := range vertices {
if err := s.validator.ValidateCoordinates(v.Latitude, v.Longitude); err != nil {
return nil, platformerrors.NewValidation("polygon vertex invalid", err)
}
if len(cleaned) == 0 || cleaned[len(cleaned)-1] != v {
cleaned = append(cleaned, v)
}
}
if len(cleaned) < 3 {
return nil, platformerrors.NewValidation("polygon requires at least 3 distinct vertices", nil)
}
if cleaned[0] != cleaned[len(cleaned)-1] {
cleaned = append(cleaned, cleaned[0])
s.log.Info("polygon ring repaired by closing first/last vertex")
}
if len(cleaned) < 4 {
return nil, platformerrors.NewValidation("polygon requires closed ring", nil)
}
return cleaned, nil
}

func (s *SpatialQueryService) buildResponse(matches []QueryMatch, start time.Time, indexUsed bool) *QueryResponse {
return &QueryResponse{
Matches:   matches,
Total:     len(matches),
QueryTime: time.Since(start),
IndexUsed: indexUsed,
}
}

func clampLimit(limit, max int) int {
if limit <= 0 {
return 1000
}
if limit > max {
return max
}
return limit
}
