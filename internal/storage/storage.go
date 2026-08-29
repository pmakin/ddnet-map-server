package storage

import (
	"path/filepath"
	"sync"
)

type HashStorage struct {
	mu     sync.RWMutex
	byHash map[string]string // hash -> path
	byName map[string]string // name -> path
	byPath map[string]string // path -> hash | reverse index to properly process fsnotify events
}

func New() *HashStorage {
	return &HashStorage{
		mu:     sync.RWMutex{},
		byHash: make(map[string]string),
		byName: make(map[string]string),
		byPath: make(map[string]string),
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

	if oldHash, exists := storage.byPath[path]; exists {
		delete(storage.byHash, oldHash)
	}

	storage.byHash[hash] = path
	// If we have multiple maps with same name, this will overwrite them, which is kinda fine for name-only lookup?
	storage.byName[name] = path
	storage.byPath[path] = hash
}

func (storage *HashStorage) RemoveByPath(path string) {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	if oldHash, exists := storage.byPath[path]; exists {
		delete(storage.byHash, oldHash)
		delete(storage.byPath, path)

		nameFull := filepath.Base(path)
		name := nameFull[:len(nameFull)-4]
		delete(storage.byName, name)
	}
}

func (storage *HashStorage) Size() int {
	storage.mu.Lock()
	defer storage.mu.Unlock()

	return len(storage.byHash)
}
