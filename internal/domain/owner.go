package domain

import "sync"

type Owner struct {
	mu    sync.RWMutex
	ID    string
	Roles []string
}

func NewOwner(id string, roles []string) *Owner {
	return &Owner{
		ID:    id,
		Roles: roles,
	}
}

func (o *Owner) HasRole(role string) bool {
	o.mu.RLock()
	defer o.mu.RUnlock()
	for _, r := range o.Roles {
		if r == role {
			return true
		}
	}
	return false
}

func (o *Owner) AddRole(role string) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.Roles = append(o.Roles, role)
}
