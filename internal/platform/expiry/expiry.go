package expiry

import (
	"sync"
	"time"
)

type ExpiryManager struct {
	mu       sync.RWMutex
	entries  map[string]time.Time
	checkFn  func(string)
}

func NewExpiryManager(checkFn func(string)) *ExpiryManager {
	return &ExpiryManager{
		entries: make(map[string]time.Time),
		checkFn: checkFn,
	}
}

func (em *ExpiryManager) Set(id string, ttl time.Duration) {
	em.mu.Lock()
	defer em.mu.Unlock()
	em.entries[id] = time.Now().Add(ttl)
}

func (em *ExpiryManager) IsExpired(id string) bool {
	em.mu.RLock()
	defer em.mu.RUnlock()

	expiry, ok := em.entries[id]
	if !ok {
		return true
	}
	return time.Now().After(expiry)
}

func (em *ExpiryManager) StartCleanup(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			em.cleanup()
		}
	}()
}

func (em *ExpiryManager) cleanup() {
	em.mu.Lock()
	defer em.mu.Unlock()

	now := time.Now()
	for id, expiry := range em.entries {
		if now.After(expiry) {
			delete(em.entries, id)
			if em.checkFn != nil {
				em.checkFn(id)
			}
		}
	}
}
