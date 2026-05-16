package helpers

import (
	"github.com/yourcompany/geoengine/internal/domain"
)

type MockIndex struct {
	Entities map[string]*domain.SpatialEntity
	QueryFn  func(lat, lon, radius float64) []domain.SpatialEntity
}

func NewMockIndex() *MockIndex {
	return &MockIndex{
		Entities: make(map[string]*domain.SpatialEntity),
	}
}

func (m *MockIndex) Insert(e *domain.SpatialEntity) error {
	m.Entities[e.ID] = e
	return nil
}

func (m *MockIndex) Remove(id string) error {
	delete(m.Entities, id)
	return nil
}

func (m *MockIndex) Query(lat, lon, radius float64) []domain.SpatialEntity {
	if m.QueryFn != nil {
		return m.QueryFn(lat, lon, radius)
	}
	var results []domain.SpatialEntity
	for _, e := range m.Entities {
		results = append(results, *e)
	}
	return results
}

func (m *MockIndex) Stats() map[string]interface{} {
	return map[string]interface{}{
		"entity_count": len(m.Entities),
	}
}
