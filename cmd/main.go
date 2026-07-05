package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/pmakin/ddnet-map-server/internal/indexer"
	"github.com/pmakin/ddnet-map-server/internal/server"
	"github.com/pmakin/ddnet-map-server/internal/storage"
)

type Config struct {
	Port       string
	TargetDir  string
	UrlPattern string
}

func loadConfig() *Config {
	defaultPort := os.Getenv("MAP_SERVER_PORT")
	if defaultPort == "" {
		defaultPort = "8080"
	}

	defaultDir := os.Getenv("MAP_SERVER_DIR")
	if defaultDir == "" {
		defaultDir = "./maps"
	}

	defaultPattern := os.Getenv("MAP_SERVER_PATTERN")
	if defaultPattern == "" {
		defaultPattern = "^/(?P<name>.*)_(?P<hash>[a-f0-9]{64}).map$"
	}

	portFlag := flag.String("port", defaultPort, "Port to run the HTTP server on")
	dirFlag := flag.String("dir", defaultDir, "Directory containing the map files")
	patternFlag := flag.String("pattern", defaultPattern, "RegEx string describing url path")

	flag.Parse()

	return &Config{
		Port:       *portFlag,
		TargetDir:  *dirFlag,
		UrlPattern: *patternFlag,
	}
}

func main() {
	config := loadConfig()

	index := storage.New()
	indexBuilder := indexer.New(config.TargetDir, index)

	//go func() {
	if err := indexBuilder.BuildIndex(); err != nil {
		log.Fatalf("Failed to build index: %s", err.Error())
		return
	}
	//}()

	webServer := server.New(index, config.UrlPattern)
	http.HandleFunc("/map/{map}", webServer.HandleMapRequest)

	log.Printf("Server starting on :%s...", config.Port)

	listenAddr := fmt.Sprintf("0.0.0.0:%s", config.Port)
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		log.Fatalf("Error opening HTTP server: %s", err.Error())
		return
	}
}
