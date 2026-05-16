package helpers

import (
	"context"

	"github.com/yourcompany/geoengine/internal/domain"
)

type MockRepository struct {
	Entities map[string]*domain.SpatialEntity
}

func NewMockRepository() *MockRepository {
	return &MockRepository{Entities: make(map[string]*domain.SpatialEntity)}
}

func (m *MockRepository) Persist(ctx context.Context, e *domain.SpatialEntity) error {
	m.Entities[e.ID] = e
	return nil
}

func (m *MockRepository) Retrieve(ctx context.Context, id string) (*domain.SpatialEntity, error) {
	if e, ok := m.Entities[id]; ok {
		return e, nil
	}
	return nil, domain.ErrNotFound
}

func (m *MockRepository) Purge(ctx context.Context, id string) error {
	delete(m.Entities, id)
	return nil
}

func (m *MockRepository) ScanNearby(ctx context.Context, lat, lon, radius float64, limit int) ([]domain.SpatialEntity, error) {
	var results []domain.SpatialEntity
	for _, e := range m.Entities {
		results = append(results, *e)
		if len(results) >= limit {
			break
		}
	}
	return results, nil
}
