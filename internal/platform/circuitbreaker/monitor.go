package circuitbreaker

import (
	"sync"
	"time"
)

type Monitor struct {
	mu         sync.RWMutex
	breakers   map[string]*CircuitBreaker
	checkInterval time.Duration
}

func NewMonitor(interval time.Duration) *Monitor {
	return &Monitor{
		breakers:      make(map[string]*CircuitBreaker),
		checkInterval: interval,
	}
}

func (m *Monitor) Register(name string, breaker *CircuitBreaker) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.breakers[name] = breaker
}

func (m *Monitor) Start() {
	go func() {
		ticker := time.NewTicker(m.checkInterval)
		defer ticker.Stop()

		for range ticker.C {
			m.checkAll()
		}
	}()
}

func (m *Monitor) checkAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, breaker := range m.breakers {
		if breaker.State() == StateOpen {
			breaker.CheckHalfOpen()
		}
	}
}

func (m *Monitor) Status() map[string]string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	status := make(map[string]string)
	for name, breaker := range m.breakers {
		status[name] = breaker.State().String()
	}
	return status
}
