package audit

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type AuditEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`
	EntityID  string    `json:"entity_id"`
	User      string    `json:"user"`
	Details   string    `json:"details"`
}

type AuditLog struct {
	mu      sync.Mutex
	file    *os.File
	entries []*AuditEntry
}

func NewAuditLog(path string) (*AuditLog, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &AuditLog{file: f, entries: make([]*AuditEntry, 0)}, nil
}

func (a *AuditLog) Log(action, entityID, user, details string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	entry := &AuditEntry{
		Timestamp: time.Now(),
		Action:    action,
		EntityID:  entityID,
		User:      user,
		Details:   details,
	}

	a.entries = append(a.entries, entry)
	data, _ := json.Marshal(entry)
	_, err := a.file.Write(append(data, n))
	return err
}

func (a *AuditLog) Flush() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.file.Sync()
}

func (a *AuditLog) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.file.Close()
}
