package config

import (
	"os"
	"sync"
	"time"
)

type Reloader struct {
	mu         sync.RWMutex
	config     *Config
	path       string
	onChange   func(*Config)
	interval   time.Duration
}

func NewReloader(path string, onChange func(*Config), interval time.Duration) *Reloader {
	return &Reloader{
		path:     path,
		onChange: onChange,
		interval: interval,
	}
}

func (r *Reloader) Start() {
	go func() {
		ticker := time.NewTicker(r.interval)
		defer ticker.Stop()

		for range ticker.C {
			r.check()
		}
	}()
}

func (r *Reloader) check() {
	info, err := os.Stat(r.path)
	if err != nil {
		return
	}

	r.mu.RLock()
	modTime := info.ModTime()
	r.mu.RUnlock()

	if modTime.After(info.ModTime()) {
		r.reload()
	}
}

func (r *Reloader) reload() {
	r.mu.Lock()
	defer r.mu.Unlock()

	cfg, err := Load(r.path)
	if err != nil {
		return
	}

	r.config = cfg
	if r.onChange != nil {
		r.onChange(cfg)
	}
}
