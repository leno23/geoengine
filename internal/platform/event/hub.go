package event

import "sync"

// Hub manages event subscribers for real-time streaming.
type Hub struct {
mu          sync.RWMutex
subscribers map[int]chan Payload
nextID      int
}

// NewHub creates a new Hub.
func NewHub() *Hub {
return &Hub{subscribers: make(map[int]chan Payload)}
}

// Subscribe registers a subscriber channel.
func (h *Hub) Subscribe(buffer int) (<-chan Payload, func()) {
if buffer <= 0 {
buffer = 50
}

h.mu.Lock()
id := h.nextID
h.nextID++
ch := make(chan Payload, buffer)
h.subscribers[id] = ch
h.mu.Unlock()

return ch, func() {
h.mu.Lock()
if existing, ok := h.subscribers[id]; ok {
delete(h.subscribers, id)
close(existing)
}
h.mu.Unlock()
}
}

// Publish broadcasts an event to subscribers.
func (h *Hub) Publish(payload Payload) {
h.mu.RLock()
defer h.mu.RUnlock()

for _, ch := range h.subscribers {
select {
case ch <- payload:
default:
}
}
}
