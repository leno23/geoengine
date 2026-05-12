package domain

import (
	"time"

	"github.com/mmcloughlin/geohash"
)

// SpatialEntity represents a geospatial record with temporal metadata.
type SpatialEntity struct {
	ID             string
	Dataset        string
	DatasetVersion int64
	Latitude       float64
	Longitude      float64
	Altitude       float64
	Metadata       map[string]interface{}
	CreatedAt      time.Time
	UpdatedAt      time.Time
	TTL            time.Duration
}

// GeoHash returns the geohash representation at precision 12.
func (e *SpatialEntity) GeoHash() string {
	return geohash.EncodeWithPrecision(e.Latitude, e.Longitude, 12)
}

// IsExpired checks whether the entity's TTL has elapsed.
func (e *SpatialEntity) IsExpired(now time.Time) bool {
    if e.TTL <= 0 {
        return false
    }
    return now.After(e.UpdatedAt.Add(e.TTL))
}
