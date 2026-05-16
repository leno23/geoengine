package degrade

import (
	"sync"
)

type DegradationMode int

const (
	ModeNormal DegradationMode = iota
	ModeDegraded
	ModeCritical
)

type DegradationManager struct {
	mu    sync.RWMutex
	mode  DegradationMode
}

func NewDegradationManager() *DegradationManager {
	return &DegradationManager{mode: ModeNormal}
}

func (dm *DegradationManager) SetMode(mode DegradationMode) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.mode = mode
}

func (dm *DegradationManager) Mode() DegradationMode {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.mode
}

func (dm *DegradationManager) IsDegraded() bool {
	return dm.Mode() != ModeNormal
}

func (dm *DegradationManager) IsCritical() bool {
	return dm.Mode() == ModeCritical
}
