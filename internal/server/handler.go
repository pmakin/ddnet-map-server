package server

import (
	"log/slog"
	"net/http"
	"regexp"

	"github.com/pmakin/ddnet-map-server/internal/storage"
)

type Server struct {
	storage    *storage.HashStorage
	urlPattern *regexp.Regexp
}

func New(storage *storage.HashStorage, pattern string) *Server {
	return &Server{
		storage:    storage,
		urlPattern: regexp.MustCompile(pattern),
	}
}

func (server *Server) HandleMapRequest(response http.ResponseWriter, request *http.Request) {
	matches := server.urlPattern.FindStringSubmatch(request.URL.Path)
	if matches == nil {
		http.Error(response, "Invalid URL format", http.StatusBadRequest)
		return
	}

	params := make(map[string]string)
	for i, name := range server.urlPattern.SubexpNames() {
		if i != 0 && name != "" {
			params[name] = matches[i]
		}
	}

	mapHash := params["hash"]
	mapName := params["name"]

	slog.Debug("New map request", "name", mapName, "hash", mapHash)

	var filePath string
	var exists bool

	if mapHash != "" {
		filePath, exists = server.storage.GetByHash(mapHash)
	} else if mapName != "" {
		filePath, exists = server.storage.GetByName(mapName)
	} else {
		http.Error(response, "Missing map identifier (name/hash)", http.StatusBadRequest)
		return
	}

	if !exists {
		http.NotFound(response, request)
		return
	}

	http.ServeFile(response, request, filePath)
}
