package storage

import (
	"sync"
)

type HashStorage struct {
	mu    sync.RWMutex
	paths map[string]string
}

func New() *HashStorage {
	return &HashStorage{
		mu:    sync.RWMutex{},
		paths: make(map[string]string),
	}
}

func (storage *HashStorage) Get(hash string) (string, bool) {
	storage.mu.RLock()
	defer storage.mu.RUnlock()

	if elem, ok := storage.paths[hash]; ok {
		return elem, true
	}
	return "", false
}

func (storage *HashStorage) Set(hash string, path string) {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	storage.paths[hash] = path
}
