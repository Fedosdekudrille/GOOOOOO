package main

import (
	"errors"
	"github.com/fedosdekudrille/distributed-system/internal/db"
	"github.com/fedosdekudrille/distributed-system/internal/logger"
	"github.com/go-chi/chi/v5"
	"golang.org/x/exp/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/fedosdekudrille/distributed-system/config"
	"github.com/fedosdekudrille/distributed-system/internal/handlers"
	"github.com/fedosdekudrille/distributed-system/internal/services"
	_ "github.com/lib/pq"
)

func main() {
	logger.InitLogger()

	// Загрузка конфигурации
	cfg, err := config.LoadConfig("config/config.yaml")
	if err != nil {
		slog.Info("Failed to load config: ", err)
	}

	// Инициализация базы данных
	if err = db.Database.OpenConnection(cfg.MainServer); err != nil {
		slog.Info("Failed to initialize database: ", err)
	}
	defer db.Database.CloseConnection()
	// Настройка роутера
	router := chi.NewRouter()
	router.Get("/getCurrTime", handlers.GetCurrTime)

	// Запуск серверов
	server := &http.Server{
		Addr:    cfg.MainServer.Address,
		Handler: router,
	}

	// Запуск синхронизации
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	go func() {
		for {
			select {
			case <-ticker.C:
				slog.Info("Starting replication")
				if err := services.PushReplication(db.Database, cfg); err != nil {
					slog.Error("Failed to replicate data: ", err)
				}

				slog.Info("Starting pull replication")
				if err := services.PullReplication(db.Database, cfg); err != nil {
					slog.Error("Failed to pull data: ", err)
				}
			}
		}
	}()

	slog.Info("Server started on port ", strconv.Itoa(cfg.MainServer.Port))
	if err = server.ListenAndServe(); err != nil && errors.Is(err, http.ErrServerClosed) {
		slog.Error("Failed to start server: ", err)
	}
	select {}
}
