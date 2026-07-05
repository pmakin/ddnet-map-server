package indexer

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/pmakin/ddnet-map-server/internal/storage"
)

type Indexer struct {
	targetDir string
	storage   *storage.HashStorage
}

func New(directory string, storage *storage.HashStorage) *Indexer {
	return &Indexer{
		targetDir: directory,
		storage:   storage,
	}
}

func (indexer *Indexer) BuildIndex() error {
	log.Printf("Building index of directory: %s", indexer.targetDir)

	err := filepath.WalkDir(indexer.targetDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if entry.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".map" {
			return nil
		}

		file, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		name := entry.Name()[:len(entry.Name())-4]
		hash := fmt.Sprintf("%x", sha256.Sum256(file))

		indexer.storage.Set(name, hash, path)
		//log.Printf("Indexed: %s (%s) -> %s", path, name, hash)
		return nil
	})
	log.Printf("Indexed %d maps", indexer.storage.Size())

	return err
}
