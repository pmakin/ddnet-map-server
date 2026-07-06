package indexer

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"log/slog"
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
	slog.Info("Building index of directory.", "path", indexer.targetDir)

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
		slog.Debug("Indexed entry.", "path", path, "name", name, "hash", hash)
		return nil
	})
	slog.Info("Indexed all maps.", "count", indexer.storage.Size())

	return err
}
