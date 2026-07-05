package storage

import (
	"sync"
)

type HashStorage struct {
	mu     sync.RWMutex
	byHash map[string]string
	byName map[string]string
}

func New() *HashStorage {
	return &HashStorage{
		mu:     sync.RWMutex{},
		byHash: make(map[string]string),
		byName: make(map[string]string),
	}
}

func (storage *HashStorage) GetByHash(hash string) (string, bool) {
	storage.mu.RLock()
	defer storage.mu.RUnlock()

	if elem, ok := storage.byHash[hash]; ok {
		return elem, true
	}
	return "", false
}

func (storage *HashStorage) GetByName(name string) (string, bool) {
	storage.mu.RLock()
	defer storage.mu.RUnlock()

	if elem, ok := storage.byName[name]; ok {
		return elem, true
	}
	return "", false
}

func (storage *HashStorage) Set(name, hash, path string) {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	storage.byHash[hash] = path
	// If we have multiple maps with same name, this will overwrite them, which is kinda fine for name-only lookup?
	storage.byName[name] = path
}

func (storage *HashStorage) Size() int {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	return len(storage.byHash)
}
