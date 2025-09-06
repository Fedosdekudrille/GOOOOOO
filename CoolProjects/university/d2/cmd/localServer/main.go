package main

import (
	"github.com/fedosdekudrille/distributed-system/internal/handlers"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
	"path"
	"strconv"
	"time"

	"github.com/fedosdekudrille/distributed-system/config"
	"github.com/fedosdekudrille/distributed-system/internal/db"
	"github.com/fedosdekudrille/distributed-system/internal/logger"
	"github.com/fedosdekudrille/distributed-system/internal/services"
	"golang.org/x/exp/slog"
)

func main() {
	logger.InitLogger()
	cfg, err := config.LoadLocalConfig(path.Join("./", "config", "local.yaml"))
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if err = db.Database.OpenConnection(cfg.ServerConfig); err != nil {
		slog.Info("Failed to initialize database: ", err)
	}
	defer db.Database.CloseConnection()

	router := chi.NewRouter()
	router.Get("/replicate", handlers.PullReplicationController)
	router.Post("/replicate", handlers.PushReplicationController)

	// Data generation
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			services.GenerateModelData(db.Database.DB, 1)
			slog.Info("Data generated")
		}
	}()

	// Time synchronization
	go func() {
		for {
			if err := services.SyncTime(cfg.MainAddress); err != nil {
				slog.Error("Failed to sync time", "error", err)
				time.Sleep(5 * time.Second)
			} else {
				slog.Info("Time successfully synchronized")
				break
			}
		}
	}()

	slog.Info("Starting server", "port", cfg.ServerConfig.Port)
	if err = http.ListenAndServe(":"+strconv.Itoa(cfg.ServerConfig.Port), router); err != nil {
		slog.Error("Server failed", "error", err)
	}
	select {} // Keep the main function running
}
