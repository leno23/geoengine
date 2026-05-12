package application

import (
"time"

"github.com/tidwall/geoengine/internal/domain"
)

// QueryFilter captures shared query constraints.
type QueryFilter struct {
Dataset        string
Limit          int
Window         domain.TimeWindow
Altitude       domain.AltitudeRange
IncludeExpired bool
}

// QueryMatch represents a query result with optional distance.
type QueryMatch struct {
Entity     domain.SpatialEntity
DistanceKM float64
}

// QueryResponse represents a standardized query result.
type QueryResponse struct {
Matches   []QueryMatch
Total     int
QueryTime time.Duration
IndexUsed bool
}
