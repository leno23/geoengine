package domain

import (
	"context"
	"time"
)

// SpatialRepository defines the persistence contract for geospatial data.
type SpatialRepository interface {
	Persist(ctx context.Context, entity *SpatialEntity) error
	Retrieve(ctx context.Context, id string) (*SpatialEntity, error)
	Purge(ctx context.Context, id string) error
	List(ctx context.Context, filter EntityFilter) ([]SpatialEntity, error)
}

// DatasetRepository defines dataset management operations.
type DatasetRepository interface {
	GetDataset(ctx context.Context, id string) (*Dataset, error)
	ListDatasets(ctx context.Context) ([]Dataset, error)
	ExportDataset(ctx context.Context, id string) (*DatasetExport, error)
	ImportDataset(ctx context.Context, id string, entities []SpatialEntity, mode ImportMode) (*DatasetExport, error)
}

// SpatialStore composes spatial and dataset operations.
type SpatialStore interface {
	SpatialRepository
	DatasetRepository
}

// EntityFilter narrows scans with dataset, temporal, and altitude constraints.
type EntityFilter struct {
	Dataset        string
	Window         TimeWindow
	Altitude       AltitudeRange
	IncludeExpired bool
	Now            time.Time
}

// TimeWindow filters entities by updated timestamps.
type TimeWindow struct {
	Start *time.Time
	End   *time.Time
}

// AltitudeRange constrains altitude values in meters.
type AltitudeRange struct {
	Min *float64
	Max *float64
}

// Dataset captures dataset metadata and versioning.
type Dataset struct {
	ID          string
	Version     int64
	EntityCount int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// DatasetExport bundles dataset metadata and entities.
type DatasetExport struct {
	Dataset  Dataset
	Entities []SpatialEntity
}

// ImportMode defines how bulk ingestion should behave.
type ImportMode string

const (
	ImportAppend  ImportMode = "append"
	ImportReplace ImportMode = "replace"
)

// Coordinate represents a WGS-84 coordinate pair.
type Coordinate struct {
	Latitude  float64
	Longitude float64
}

// BoundingBox represents a rectangular bounding box.
type BoundingBox struct {
	Min Coordinate
	Max Coordinate
}

// IndexMode enumerates supported index query types.
type IndexMode string

const (
	IndexModeRadius       IndexMode = "radius"
	IndexModeBoundingBox  IndexMode = "bbox"
	IndexModePolygon      IndexMode = "polygon"
	IndexModeNearest      IndexMode = "nearest"
)

// IndexQuery describes a spatial lookup against an index.
type IndexQuery struct {
	Mode           IndexMode
	Center         Coordinate
	AltitudeMeters *float64
	RadiusKM       float64
	BoundingBox    *BoundingBox
	Polygon        []Coordinate
	Limit          int
	Use3D          bool
}

// IndexMatch captures candidate identifiers with optional distance.
type IndexMatch struct {
	ID         string
	DistanceKM float64
}

// IndexEngine defines the spatial indexing contract.
type IndexEngine interface {
	Insert(entity *SpatialEntity) error
	Remove(id string) error
	Search(query IndexQuery) ([]IndexMatch, error)
	Stats() IndexStats
}

// IndexStats holds operational telemetry.
type IndexStats struct {
	EntityCount int64
	MemoryBytes int64
	Depth       int
}
