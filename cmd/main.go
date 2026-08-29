package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/pmakin/ddnet-map-server/internal/indexer"
	"github.com/pmakin/ddnet-map-server/internal/server"
	"github.com/pmakin/ddnet-map-server/internal/storage"
)

type Config struct {
	LogLevel   string
	Port       string
	TargetDir  string
	UrlPattern string
}

func loadConfig() *Config {
	defaultLogLevel := os.Getenv("MAP_SERVER_LOG_LEVEL")
	if defaultLogLevel == "" {
		defaultLogLevel = "Info"
	}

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

	logLevelFlag := flag.String("loglevel", defaultLogLevel, "Log level (debug, info, warn, error")
	portFlag := flag.String("port", defaultPort, "Port to run the HTTP server on")
	dirFlag := flag.String("dir", defaultDir, "Directory containing the map files")
	patternFlag := flag.String("pattern", defaultPattern, "RegEx string describing url path")

	flag.Parse()

	return &Config{
		LogLevel:   *logLevelFlag,
		Port:       *portFlag,
		TargetDir:  *dirFlag,
		UrlPattern: *patternFlag,
	}
}

func LevelFromString(l *slog.Level, s string) {
	switch strings.ToUpper(strings.TrimSpace(s)) {
	case "DEBUG":
		*l = slog.LevelDebug
	case "INFO":
		*l = slog.LevelInfo
	case "WARN":
		*l = slog.LevelWarn
	case "ERROR":
		*l = slog.LevelError
	default:
		*l = slog.LevelInfo
	}
}

func main() {
	config := loadConfig()

	logLevel := slog.LevelInfo
	LevelFromString(&logLevel, config.LogLevel)
	slog.SetLogLoggerLevel(logLevel)

	index := storage.New()
	indexBuilder := indexer.New(config.TargetDir, index)

	if err := indexBuilder.BuildIndex(); err != nil {
		slog.Error("Failed to build index.", "error", err.Error())
		return
	}

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		slog.Error("Failed to create filesystem watcher, index won't be rebuilt any further.", "error", err.Error())
	} else {
		defer watcher.Close()
		go func() {
			for {
				select {
				case event, ok := <-watcher.Events:
					if !ok {
						return
					}
					if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
						slog.Debug("New event.", "event", event.Op.String(), "file", event.Name)

						err := indexBuilder.Append(event.Name)
						if err != nil {
							slog.Warn("Failed to rebuild index.", "error", err.Error())
							continue
						}
					} else if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
						index.RemoveByPath(event.Name)
					}
				case err, ok := <-watcher.Errors:
					if !ok {
						return
					}
					slog.Error("Filesystem watcher failed.", "error", err.Error())
				}
			}
		}()

		err = watcher.Add(config.TargetDir)
		if err != nil {
			slog.Error("Failed to add watcher directory.", "error", err.Error())
		}
		slog.Info("Added filesystem watcher.", "path", config.TargetDir)
	}

	webServer := server.New(index, config.UrlPattern)
	http.HandleFunc("/", webServer.HandleMapRequest)

	slog.Info("Server starting...", "port", config.Port)

	listenAddr := fmt.Sprintf("0.0.0.0:%s", config.Port)
	if err := http.ListenAndServe(listenAddr, nil); err != nil {
		slog.Error("Error opening HTTP server.", "error", err.Error())
		return
	}
}
