package web

import (
	"log"
	"net/http"

	"github.com/pmakin/ddnet-map-server/internal/storage"
)

type Server struct {
	storage *storage.HashStorage
}

func NewServer(storage *storage.HashStorage) *Server {
	return &Server{
		storage: storage,
	}
}

func (server *Server) HandleMapRequest(response http.ResponseWriter, request *http.Request) {
	mapHash := request.PathValue("map")
	log.Printf("New map request: %s", mapHash)

	if mapHash == "" {
		http.Error(response, "Missing hash parameter", http.StatusBadRequest)
		return
	}

	filePath, exists := server.storage.Get(mapHash, storage.Hash)
	if !exists {
		http.NotFound(response, request)
		return
	}

	http.ServeFile(response, request, filePath)
}
