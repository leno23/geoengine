package storage

import (
	"os"
	"sync"
)

type AOF struct {
	mu   sync.Mutex
	file *os.File
}

func NewAOF(path string) (*AOF, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	return &AOF{file: f}, nil
}

func (a *AOF) Append(data []byte) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	_, err := a.file.Write(data)
	if err != nil {
		return err
	}

	return a.file.Sync()
}

func (a *AOF) Close() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.file.Sync()
}
