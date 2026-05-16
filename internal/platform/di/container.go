package di

import "sync"

type Container struct {
	mu         sync.RWMutex
	services   map[string]interface{}
	factories  map[string]func() interface{}
}

func NewContainer() *Container {
	return &Container{
		services:  make(map[string]interface{}),
		factories: make(map[string]func() interface{}),
	}
}

func (c *Container) Register(name string, service interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.services[name] = service
}

func (c *Container) RegisterFactory(name string, factory func() interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.factories[name] = factory
}

func (c *Container) Resolve(name string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if s, ok := c.services[name]; ok {
		return s, nil
	}
	if f, ok := c.factories[name]; ok {
		return f(), nil
	}
	return nil, ErrServiceNotFound
}
