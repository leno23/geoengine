package flags

import (
	"sync"
)

type FeatureFlags struct {
	mu     sync.RWMutex
	flags  map[string]bool
}

func NewFeatureFlags() *FeatureFlags {
	return &FeatureFlags{
		flags: make(map[string]bool),
	}
}

func (ff *FeatureFlags) Enable(name string) {
	ff.mu.Lock()
	defer ff.mu.Unlock()
	ff.flags[name] = true
}

func (ff *FeatureFlags) Disable(name string) {
	ff.mu.Lock()
	defer ff.mu.Unlock()
	ff.flags[name] = false
}

func (ff *FeatureFlags) IsEnabled(name string) bool {
	ff.mu.RLock()
	defer ff.mu.RUnlock()
	return ff.flags[name]
}

func (ff *FeatureFlags) List() map[string]bool {
	ff.mu.RLock()
	defer ff.mu.RUnlock()

	result := make(map[string]bool)
	for k, v := range ff.flags {
		result[k] = v
	}
	return result
}
