package dedup

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
)

type Deduplicator struct {
	mu    sync.RWMutex
	seen  map[string]bool
}

func NewDeduplicator() *Deduplicator {
	return &Deduplicator{
		seen: make(map[string]bool),
	}
}

func (d *Deduplicator) IsDuplicate(data string) bool {
	hash := hashString(data)

	d.mu.RLock()
	_, exists := d.seen[hash]
	d.mu.RUnlock()

	return exists
}

func (d *Deduplicator) Mark(data string) {
	hash := hashString(data)

	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen[hash] = true
}

func (d *Deduplicator) Clear() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seen = make(map[string]bool)
}

func hashString(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
