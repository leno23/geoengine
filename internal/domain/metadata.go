package domain

import (
	"sync"
	"time"
)

type Metadata struct {
	mu        sync.RWMutex
	CreatedAt time.Time            `json:"created_at"`
	UpdatedAt time.Time            `json:"updated_at"`
	Version   int                  `json:"version"`
	Labels    map[string]string    `json:"labels"`
}

func NewMetadata() *Metadata {
	now := time.Now()
	return &Metadata{
		CreatedAt: now,
		UpdatedAt: now,
		Version:   1,
		Labels:    make(map[string]string),
	}
}

func (m *Metadata) Touch() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.UpdatedAt = time.Now()
	m.Version++
}

func (m *Metadata) SetLabel(key, value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Labels[key] = value
}

func (m *Metadata) GetLabel(key string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.Labels[key]
	return v, ok
}

func (m *Metadata) RemoveLabel(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Labels, key)
}
