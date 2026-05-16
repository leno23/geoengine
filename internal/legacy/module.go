package legacy

import (
	"sync"
)

type Module struct {
	mu      sync.RWMutex
	enabled bool
	name    string
}

func NewModule(name string) *Module {
	return &Module{name: name, enabled: true}
}

func (m *Module) Enable() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enabled = true
}

func (m *Module) Disable() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.enabled = false
}

func (m *Module) IsEnabled() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.enabled
}

func (m *Module) Name() string {
	return m.name
}
