package application

import (
"context"
"strings"
"time"

"github.com/tidwall/geoengine/internal/domain"
platformerrors "github.com/tidwall/geoengine/internal/platform/errors"
"github.com/tidwall/geoengine/internal/platform/event"
"github.com/tidwall/geoengine/internal/platform/logger"
"github.com/tidwall/geoengine/internal/platform/validator"
)

// IngestionService handles writes to the spatial store.
type IngestionService struct {
store     domain.SpatialStore
index     domain.IndexEngine
validator *validator.SpatialValidator
events    *event.Hub
hooks     *HookService
log       logger.Logger
now       func() time.Time
}

// NewIngestionService constructs a new ingestion service.
func NewIngestionService(
store domain.SpatialStore,
index domain.IndexEngine,
events *event.Hub,
hooks *HookService,
log logger.Logger,
) *IngestionService {
return &IngestionService{
store:     store,
index:     index,
validator: validator.NewSpatialValidator(),
events:    events,
hooks:     hooks,
log:       log.WithComponent("ingestion_service"),
now:       time.Now,
}
}

// IngestResult captures the result of a single ingest operation.
type IngestResult struct {
Entity  domain.SpatialEntity
Dataset domain.Dataset
}

// BulkImportResult captures the result of a bulk import.
type BulkImportResult struct {
Dataset domain.Dataset
Count   int
}

// UpsertEntity ingests or updates a spatial entity.
func (s *IngestionService) UpsertEntity(ctx context.Context, entity domain.SpatialEntity) (*IngestResult, error) {
if strings.TrimSpace(entity.Dataset) == "" {
return nil, platformerrors.NewValidation("dataset is required", nil)
}
if err := s.validator.ValidateDatasetID(entity.Dataset); err != nil {
return nil, platformerrors.NewValidation("dataset validation failed", err)
}
if strings.TrimSpace(entity.ID) == "" {
return nil, platformerrors.NewValidation("entity id is required", nil)
}
if err := s.validator.ValidateCoordinates(entity.Latitude, entity.Longitude); err != nil {
return nil, platformerrors.NewValidation("coordinate validation failed", err)
}
if entity.TTL < 0 {
return nil, platformerrors.NewValidation("ttl must be non-negative", nil)
}

now := s.now().UTC()
if entity.CreatedAt.IsZero() {
entity.CreatedAt = now
}
entity.UpdatedAt = now

if err := s.store.Persist(ctx, &entity); err != nil {
return nil, err
}
if err := s.index.Insert(&entity); err != nil {
s.log.Error("index insert failed", "error", err)
return nil, platformerrors.NewInternal("index update failed", err)
}

dataset, err := s.store.GetDataset(ctx, entity.Dataset)
if err != nil {
return nil, err
}

result := &IngestResult{Entity: entity, Dataset: *dataset}
s.publishEvent(event.Payload{
Type:      event.EventIngested,
Dataset:   entity.Dataset,
EntityID:  entity.ID,
Version:   dataset.Version,
Timestamp: now,
})
return result, nil
}

// DeleteEntity removes an entity from the store.
func (s *IngestionService) DeleteEntity(ctx context.Context, id string) (*domain.Dataset, error) {
entity, err := s.store.Retrieve(ctx, id)
if err != nil {
return nil, err
}
if err := s.store.Purge(ctx, id); err != nil {
return nil, err
}
if err := s.index.Remove(id); err != nil {
s.log.Error("index remove failed", "error", err)
}

dataset, err := s.store.GetDataset(ctx, entity.Dataset)
if err != nil {
return nil, err
}

s.publishEvent(event.Payload{
Type:      event.EventDeleted,
Dataset:   entity.Dataset,
EntityID:  entity.ID,
Version:   dataset.Version,
Timestamp: s.now().UTC(),
})
return dataset, nil
}

// BulkImport ingests a batch of entities into a dataset.
func (s *IngestionService) BulkImport(ctx context.Context, datasetID string, entities []domain.SpatialEntity, mode domain.ImportMode) (*BulkImportResult, error) {
if strings.TrimSpace(datasetID) == "" {
return nil, platformerrors.NewValidation("dataset id is required", nil)
}
if err := s.validator.ValidateDatasetID(datasetID); err != nil {
return nil, platformerrors.NewValidation("dataset validation failed", err)
}
if mode == "" {
mode = domain.ImportAppend
}

now := s.now().UTC()
sanitized := make([]domain.SpatialEntity, 0, len(entities))
for _, entity := range entities {
if strings.TrimSpace(entity.ID) == "" {
return nil, platformerrors.NewValidation("entity id is required", nil)
}
if err := s.validator.ValidateCoordinates(entity.Latitude, entity.Longitude); err != nil {
return nil, platformerrors.NewValidation("coordinate validation failed", err)
}
if entity.TTL < 0 {
return nil, platformerrors.NewValidation("ttl must be non-negative", nil)
}
entity.Dataset = datasetID
if entity.CreatedAt.IsZero() {
entity.CreatedAt = now
}
entity.UpdatedAt = now
sanitized = append(sanitized, entity)
}

previous, _ := s.store.ExportDataset(ctx, datasetID)
imported, err := s.store.ImportDataset(ctx, datasetID, sanitized, mode)
if err != nil {
return nil, err
}
if previous != nil {
for _, entity := range previous.Entities {
_ = s.index.Remove(entity.ID)
}
}
for _, entity := range imported.Entities {
_ = s.index.Insert(&entity)
}

s.publishEvent(event.Payload{
Type:      event.EventImported,
Dataset:   datasetID,
Version:   imported.Dataset.Version,
Timestamp: now,
Count:     len(imported.Entities),
})
return &BulkImportResult{Dataset: imported.Dataset, Count: len(imported.Entities)}, nil
}

func (s *IngestionService) publishEvent(payload event.Payload) {
if s.events != nil {
s.events.Publish(payload)
}
if s.hooks != nil {
s.hooks.Dispatch(payload)
}
}
