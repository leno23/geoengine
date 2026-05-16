package snapshot

import (
	"encoding/json"
	"sync"
	"time"
)

type Snapshot struct {
	ID        string                 `json:"id"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

type SnapshotManager struct {
	mu        sync.RWMutex
	snapshots map[string][]Snapshot
	maxPerEntity int
}

func NewSnapshotManager(maxPerEntity int) *SnapshotManager {
	return &SnapshotManager{
		snapshots:    make(map[string][]Snapshot),
		maxPerEntity: maxPerEntity,
	}
}

func (sm *SnapshotManager) Create(entityID string, data map[string]interface{}) Snapshot {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	snapshot := Snapshot{
		ID:        generateID(),
		Timestamp: time.Now(),
		Data:      data,
	}

	sm.snapshots[entityID] = append(sm.snapshots[entityID], snapshot)

	if len(sm.snapshots[entityID]) > sm.maxPerEntity {
		sm.snapshots[entityID] = sm.snapshots[entityID][1:]
	}

	return snapshot
}

func (sm *SnapshotManager) Get(entityID string) []Snapshot {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return sm.snapshots[entityID]
}
