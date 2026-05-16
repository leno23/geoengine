package db

import (
	"context"
	"sync"
	"time"
)

type ConnectionPool struct {
	mu          sync.Mutex
	connections []*Connection
	maxSize     int
	idleTimeout time.Duration
}

type Connection struct {
	ID        string
	LastUsed  time.Time
	InUse     bool
}

func NewConnectionPool(maxSize int, idleTimeout time.Duration) *ConnectionPool {
	return &ConnectionPool{
		connections: make([]*Connection, 0, maxSize),
		maxSize:     maxSize,
		idleTimeout: idleTimeout,
	}
}

func (cp *ConnectionPool) Acquire(ctx context.Context) (*Connection, error) {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	for _, c := range cp.connections {
		if !c.InUse {
			c.InUse = true
			c.LastUsed = time.Now()
			return c, nil
		}
	}

	if len(cp.connections) < cp.maxSize {
		c := &Connection{
			ID:       generateID(),
			InUse:    true,
			LastUsed: time.Now(),
		}
		cp.connections = append(cp.connections, c)
		return c, nil
	}

	return nil, ErrPoolExhausted
}

func (cp *ConnectionPool) Release(c *Connection) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	c.InUse = false
	c.LastUsed = time.Now()
}

func (cp *ConnectionPool) Cleanup() {
	cp.mu.Lock()
	defer cp.mu.Unlock()

	now := time.Now()
	var active []*Connection
	for _, c := range cp.connections {
		if c.InUse || now.Sub(c.LastUsed) < cp.idleTimeout {
			active = append(active, c)
		}
	}
	cp.connections = active
}
