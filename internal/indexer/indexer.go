package indexer

import (
	"crypto/sha256"
	"errors"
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
	err := indexer.appendFolder(indexer.targetDir)
	slog.Info("Indexed all maps.", "count", indexer.storage.Size())

	return err
}

func (indexer *Indexer) Append(path string) error {
	slog.Info("Appending to index.", "path", path)

	fileInfo, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !fileInfo.IsDir() {
		err = indexer.appendFile(path)
	} else {
		err = indexer.appendFolder(path)
	}

	return err
}

func (indexer *Indexer) appendFile(path string) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return err
	}

	if fileInfo.IsDir() {
		return errors.New("path is not a file")
	}

	if filepath.Ext(path) != ".map" {
		return errors.New("file isn't a map file")
	}

	file, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	name := fileInfo.Name()[:len(fileInfo.Name())-4]
	hash := fmt.Sprintf("%x", sha256.Sum256(file))

	indexer.storage.Set(name, hash, path)
	slog.Debug("Indexed entry.", "path", path, "name", name, "hash", hash)
	return nil
}

func (indexer *Indexer) appendFolder(path string) error {
	fileInfo, err := os.Stat(path)
	if err != nil {
		return err
	}

	if !fileInfo.IsDir() {
		return errors.New("path is not a dir")
	}

	err = filepath.WalkDir(path, func(entryPath string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if filepath.Ext(entryPath) != ".map" {
			return nil
		}
		return indexer.appendFile(entryPath)
	})

	return err
}
