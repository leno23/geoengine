package notification

import (
	"sync"
)

type Event struct {
	Type     string
	EntityID string
	Data     interface{}
}

type Handler func(Event)

type Notifier struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func NewNotifier() *Notifier {
	return &Notifier{
		handlers: make(map[string][]Handler),
	}
}

func (n *Notifier) On(eventType string, handler Handler) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.handlers[eventType] = append(n.handlers[eventType], handler)
}

func (n *Notifier) Emit(event Event) {
	n.mu.RLock()
	defer n.mu.RUnlock()

	for _, handler := range n.handlers[event.Type] {
		go handler(event)
	}
}
