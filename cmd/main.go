package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/pmakin/ddnet-map-server/internal/indexer"
	hash "github.com/pmakin/ddnet-map-server/internal/storage"
	"github.com/pmakin/ddnet-map-server/internal/web"
)

type Config struct {
	Port      string
	TargetDir string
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

	portFlag := flag.String("port", defaultPort, "Port to run the HTTP server on")
	dirFlag := flag.String("dir", defaultDir, "Directory containing the map files")

	flag.Parse()

	return &Config{
		Port:      *portFlag,
		TargetDir: *dirFlag,
	}
}

func main() {
	config := loadConfig()

	storage := hash.New()
	index := indexer.New(config.TargetDir, storage)

	//go func() {
	if err := index.BuildIndex(); err != nil {
		log.Fatalf("Failed to build index: %s", err.Error())
		return
	}
	//}()

	webServer := web.NewServer(storage)
	http.HandleFunc("/map/{map}", webServer.HandleMapRequest)

	log.Printf("Server starting on :%s...", config.Port)

	listenAddr := fmt.Sprintf("0.0.0.0:%s", config.Port)
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		log.Fatalf("Error opening HTTP server: %s", err.Error())
		return
	}
}
