package event

import (
"crypto/rand"
"encoding/hex"
"strings"
"sync"
"time"
)

// Hook represents a registered webhook configuration.
type Hook struct {
ID        string    `json:"id"`
URL       string    `json:"url"`
Events    []Type    `json:"events"`
CreatedAt time.Time `json:"created_at"`
}

// Registry stores webhook registrations.
type Registry struct {
mu    sync.RWMutex
hooks map[string]Hook
}

// NewRegistry constructs a new Registry.
func NewRegistry() *Registry {
return &Registry{hooks: make(map[string]Hook)}
}

// Register adds a new hook.
func (r *Registry) Register(url string, events []Type) Hook {
r.mu.Lock()
defer r.mu.Unlock()

hook := Hook{
ID:        newID("hook"),
URL:       strings.TrimSpace(url),
Events:    events,
CreatedAt: time.Now().UTC(),
}
r.hooks[hook.ID] = hook
return hook
}

// Remove deletes a hook by id.
func (r *Registry) Remove(id string) bool {
r.mu.Lock()
defer r.mu.Unlock()

if _, ok := r.hooks[id]; !ok {
return false
}
delete(r.hooks, id)
return true
}

// List returns all registered hooks.
func (r *Registry) List() []Hook {
r.mu.RLock()
defer r.mu.RUnlock()

out := make([]Hook, 0, len(r.hooks))
for _, hook := range r.hooks {
out = append(out, hook)
}
return out
}

func newID(prefix string) string {
buf := make([]byte, 8)
_, _ = rand.Read(buf)
return prefix + "-" + hex.EncodeToString(buf)
}
