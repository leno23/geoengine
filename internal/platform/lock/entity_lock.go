package lock

import (
	"errors"
	"sync"
	"time"
)

var ErrLocked = errors.New("entity is locked")

type EntityLock struct {
	mu      sync.RWMutex
	locks   map[string]*LockInfo
	timeout time.Duration
}

type LockInfo struct {
	Owner     string
	ExpiresAt time.Time
}

func NewEntityLock(timeout time.Duration) *EntityLock {
	return &EntityLock{
		locks:   make(map[string]*LockInfo),
		timeout: timeout,
	}
}

func (el *EntityLock) Acquire(id, owner string) error {
	el.mu.Lock()
	defer el.mu.Unlock()

	info, exists := el.locks[id]
	if exists && time.Now().Before(info.ExpiresAt) {
		return ErrLocked
	}

	el.locks[id] = &LockInfo{
		Owner:     owner,
		ExpiresAt: time.Now().Add(el.timeout),
	}
	return nil
}

func (el *EntityLock) Release(id, owner string) error {
	el.mu.Lock()
	defer el.mu.Unlock()

	info, exists := el.locks[id]
	if !exists {
		return nil
	}

	if info.Owner != owner {
		return errors.New("lock owner mismatch")
	}

	delete(el.locks, id)
	return nil
}
