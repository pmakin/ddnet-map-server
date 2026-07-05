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

type LookupType int

const (
	Hash LookupType = iota
	Name
)

func (storage *HashStorage) Get(value string, lookup LookupType) (string, bool) {
	storage.mu.RLock()
	defer storage.mu.RUnlock()

	var elem string
	var ok bool

	if lookup == Hash {
		elem, ok = storage.byHash[value]
	} else if lookup == Name {
		elem, ok = storage.byName[value]
	}

	if ok {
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
