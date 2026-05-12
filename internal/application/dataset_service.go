package application

import (
"context"

"github.com/tidwall/geoengine/internal/domain"
"github.com/tidwall/geoengine/internal/platform/logger"
)

// DatasetService handles dataset management operations.
type DatasetService struct {
store domain.SpatialStore
index domain.IndexEngine
log   logger.Logger
}

// NewDatasetService constructs a dataset service.
func NewDatasetService(store domain.SpatialStore, index domain.IndexEngine, log logger.Logger) *DatasetService {
return &DatasetService{
store: store,
index: index,
log:   log.WithComponent("dataset_service"),
}
}

// ListDatasets returns all datasets.
func (s *DatasetService) ListDatasets(ctx context.Context) ([]domain.Dataset, error) {
return s.store.ListDatasets(ctx)
}

// GetDataset returns metadata for a dataset.
func (s *DatasetService) GetDataset(ctx context.Context, id string) (*domain.Dataset, error) {
return s.store.GetDataset(ctx, id)
}

// ExportDataset returns metadata and entities for a dataset.
func (s *DatasetService) ExportDataset(ctx context.Context, id string) (*domain.DatasetExport, error) {
return s.store.ExportDataset(ctx, id)
}

// IndexStats returns spatial index statistics.
func (s *DatasetService) IndexStats(ctx context.Context) domain.IndexStats {
_ = ctx
return s.index.Stats()
}
