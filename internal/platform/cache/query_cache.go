package cache

import (
	"sync"
	"time"
)

type QueryCache struct {
	mu       sync.RWMutex
	entries  map[string]*cacheEntry
	maxSize  int
	defaultTTL time.Duration
}

type cacheEntry struct {
	data      interface{}
	expiresAt time.Time
}

func NewQueryCache(maxSize int, ttl time.Duration) *QueryCache {
	return &QueryCache{
		entries:    make(map[string]*cacheEntry),
		maxSize:    maxSize,
		defaultTTL: ttl,
	}
}

func (qc *QueryCache) Get(key string) (interface{}, bool) {
	qc.mu.RLock()
	defer qc.mu.RUnlock()

	entry, ok := qc.entries[key]
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.data, true
}

func (qc *QueryCache) Set(key string, data interface{}) {
	qc.mu.Lock()
	defer qc.mu.Unlock()

	if len(qc.entries) >= qc.maxSize {
		qc.evict()
	}

	qc.entries[key] = &cacheEntry{
		data:      data,
		expiresAt: time.Now().Add(qc.defaultTTL),
	}
}

func (qc *QueryCache) evict() {
	for k := range qc.entries {
		delete(qc.entries, k)
		break
	}
}

func (qc *QueryCache) Invalidate(key string) {
	qc.mu.Lock()
	defer qc.mu.Unlock()
	delete(qc.entries, key)
}
