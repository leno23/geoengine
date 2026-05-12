package memory

import (
"context"
"fmt"
"sort"
"strings"
"sync"
"time"

"github.com/tidwall/geoengine/internal/domain"
platformerrors "github.com/tidwall/geoengine/internal/platform/errors"
)

// Store provides an in-memory implementation of the spatial store.
type Store struct {
mu             sync.RWMutex
entities       map[string]*domain.SpatialEntity
datasets       map[string]*domain.Dataset
datasetEntries map[string]map[string]struct{}
}

// NewStore constructs a new in-memory store.
func NewStore() *Store {
return &Store{
entities:       make(map[string]*domain.SpatialEntity),
datasets:       make(map[string]*domain.Dataset),
datasetEntries: make(map[string]map[string]struct{}),
}
}

// Persist inserts or updates a spatial entity.
func (s *Store) Persist(ctx context.Context, entity *domain.SpatialEntity) error {
_ = ctx
if entity == nil {
return platformerrors.NewValidation("entity is required", nil)
}
if strings.TrimSpace(entity.ID) == "" {
return platformerrors.NewValidation("entity id is required", nil)
}
if strings.TrimSpace(entity.Dataset) == "" {
return platformerrors.NewValidation("dataset is required", nil)
}

now := time.Now().UTC()
clone := cloneEntity(entity)
if clone.CreatedAt.IsZero() {
clone.CreatedAt = now
}
clone.UpdatedAt = now

s.mu.Lock()
defer s.mu.Unlock()

if existing, ok := s.entities[clone.ID]; ok && existing.Dataset != clone.Dataset {
s.removeFromDatasetLocked(existing.Dataset, clone.ID, now)
}

dataset := s.ensureDatasetLocked(clone.Dataset, now)
if _, ok := s.entities[clone.ID]; !ok || dataset.ID != clone.Dataset {
dataset.EntityCount++
}
dataset.Version++
dataset.UpdatedAt = now
clone.DatasetVersion = dataset.Version

s.entities[clone.ID] = &clone
s.addToDatasetLocked(clone.Dataset, clone.ID)

return nil
}

// Retrieve returns a spatial entity by id.
func (s *Store) Retrieve(ctx context.Context, id string) (*domain.SpatialEntity, error) {
_ = ctx
if strings.TrimSpace(id) == "" {
return nil, platformerrors.NewValidation("entity id is required", nil)
}

s.mu.RLock()
defer s.mu.RUnlock()

entity, ok := s.entities[id]
if !ok {
return nil, platformerrors.NewNotFound(fmt.Sprintf("entity %s not found", id), nil)
}
clone := cloneEntity(entity)
return &clone, nil
}

// Purge removes a spatial entity by id.
func (s *Store) Purge(ctx context.Context, id string) error {
_ = ctx
if strings.TrimSpace(id) == "" {
return platformerrors.NewValidation("entity id is required", nil)
}

now := time.Now().UTC()

s.mu.Lock()
defer s.mu.Unlock()

entity, ok := s.entities[id]
if !ok {
return platformerrors.NewNotFound(fmt.Sprintf("entity %s not found", id), nil)
}
delete(s.entities, id)
s.removeFromDatasetLocked(entity.Dataset, id, now)
return nil
}

// List scans for entities matching the provided filter.
func (s *Store) List(ctx context.Context, filter domain.EntityFilter) ([]domain.SpatialEntity, error) {
_ = ctx
now := filter.Now
if now.IsZero() {
now = time.Now().UTC()
}

s.mu.RLock()
defer s.mu.RUnlock()

results := make([]domain.SpatialEntity, 0, len(s.entities))
for _, entity := range s.entities {
if !matchesFilter(entity, filter, now) {
continue
}
results = append(results, cloneEntity(entity))
}
return results, nil
}

// GetDataset returns metadata for a dataset.
func (s *Store) GetDataset(ctx context.Context, id string) (*domain.Dataset, error) {
_ = ctx
if strings.TrimSpace(id) == "" {
return nil, platformerrors.NewValidation("dataset id is required", nil)
}

s.mu.RLock()
defer s.mu.RUnlock()

dataset, ok := s.datasets[id]
if !ok {
return nil, platformerrors.NewNotFound(fmt.Sprintf("dataset %s not found", id), nil)
}
copy := *dataset
return &copy, nil
}

// ListDatasets returns all known datasets.
func (s *Store) ListDatasets(ctx context.Context) ([]domain.Dataset, error) {
_ = ctx
s.mu.RLock()
defer s.mu.RUnlock()

out := make([]domain.Dataset, 0, len(s.datasets))
for _, dataset := range s.datasets {
out = append(out, *dataset)
}
sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
return out, nil
}

// ExportDataset returns dataset metadata and all entities in the dataset.
func (s *Store) ExportDataset(ctx context.Context, id string) (*domain.DatasetExport, error) {
_ = ctx
if strings.TrimSpace(id) == "" {
return nil, platformerrors.NewValidation("dataset id is required", nil)
}

s.mu.RLock()
defer s.mu.RUnlock()

dataset, ok := s.datasets[id]
if !ok {
return nil, platformerrors.NewNotFound(fmt.Sprintf("dataset %s not found", id), nil)
}

entities := s.collectDatasetLocked(id)
return &domain.DatasetExport{Dataset: *dataset, Entities: entities}, nil
}

// ImportDataset ingests entities into a dataset with the provided mode.
func (s *Store) ImportDataset(ctx context.Context, id string, entities []domain.SpatialEntity, mode domain.ImportMode) (*domain.DatasetExport, error) {
_ = ctx
if strings.TrimSpace(id) == "" {
return nil, platformerrors.NewValidation("dataset id is required", nil)
}

now := time.Now().UTC()

s.mu.Lock()
defer s.mu.Unlock()

if mode == domain.ImportReplace {
s.clearDatasetLocked(id)
}

dataset := s.ensureDatasetLocked(id, now)
dataset.Version++
dataset.UpdatedAt = now

for _, entity := range entities {
clone := cloneEntity(&entity)
if strings.TrimSpace(clone.ID) == "" {
return nil, platformerrors.NewValidation("entity id is required", nil)
}
clone.Dataset = id
if clone.CreatedAt.IsZero() {
clone.CreatedAt = now
}
clone.UpdatedAt = now
clone.DatasetVersion = dataset.Version

if existing, ok := s.entities[clone.ID]; ok && existing.Dataset != id {
s.removeFromDatasetLocked(existing.Dataset, clone.ID, now)
}

if _, ok := s.entities[clone.ID]; !ok || clone.Dataset != id {
dataset.EntityCount++
}
s.entities[clone.ID] = &clone
s.addToDatasetLocked(id, clone.ID)
}

dataset.EntityCount = int64(len(s.datasetEntries[id]))
return &domain.DatasetExport{Dataset: *dataset, Entities: s.collectDatasetLocked(id)}, nil
}

func (s *Store) ensureDatasetLocked(id string, now time.Time) *domain.Dataset {
dataset, ok := s.datasets[id]
if ok {
return dataset
}
dataset = &domain.Dataset{
ID:        id,
Version:   1,
CreatedAt: now,
UpdatedAt: now,
}
s.datasets[id] = dataset
if _, ok := s.datasetEntries[id]; !ok {
s.datasetEntries[id] = make(map[string]struct{})
}
return dataset
}

func (s *Store) removeFromDatasetLocked(datasetID, id string, now time.Time) {
entries, ok := s.datasetEntries[datasetID]
if ok {
delete(entries, id)
}
if dataset, ok := s.datasets[datasetID]; ok {
if dataset.EntityCount > 0 {
dataset.EntityCount--
}
dataset.Version++
dataset.UpdatedAt = now
}
}

func (s *Store) addToDatasetLocked(datasetID, id string) {
entries, ok := s.datasetEntries[datasetID]
if !ok {
entries = make(map[string]struct{})
s.datasetEntries[datasetID] = entries
}
entries[id] = struct{}{}
}

func (s *Store) clearDatasetLocked(datasetID string) {
entries, ok := s.datasetEntries[datasetID]
if ok {
for id := range entries {
delete(s.entities, id)
}
}
s.datasetEntries[datasetID] = make(map[string]struct{})
if dataset, ok := s.datasets[datasetID]; ok {
dataset.EntityCount = 0
}
}

func (s *Store) collectDatasetLocked(datasetID string) []domain.SpatialEntity {
entries := s.datasetEntries[datasetID]
entities := make([]domain.SpatialEntity, 0, len(entries))
for id := range entries {
entity, ok := s.entities[id]
if !ok {
continue
}
entities = append(entities, cloneEntity(entity))
}
return entities
}

func cloneEntity(entity *domain.SpatialEntity) domain.SpatialEntity {
clone := *entity
clone.Metadata = cloneMetadata(entity.Metadata)
return clone
}

func cloneMetadata(metadata map[string]interface{}) map[string]interface{} {
if metadata == nil {
return nil
}
clone := make(map[string]interface{}, len(metadata))
for key, value := range metadata {
clone[key] = value
}
return clone
}

func matchesFilter(entity *domain.SpatialEntity, filter domain.EntityFilter, now time.Time) bool {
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
