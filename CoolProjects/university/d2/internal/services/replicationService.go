package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/fedosdekudrille/distributed-system/internal/db"
	"github.com/fedosdekudrille/distributed-system/models"
	"golang.org/x/exp/slog"
	"log"
	"net/http"
	url2 "net/url"

	"github.com/fedosdekudrille/distributed-system/config"
)

func PushReplication(database *db.DB, globalcfg *config.GlobalConfig) error {
	// Logic for push replication
	slog.Info("Push replication logic here")

	for _, server := range globalcfg.LocalServers {
		// Skip the main server
		if server.ServerNumber != 0 {
			allTelemetryData, err := database.GetAllTelemetryData(server.ServerNumber)
			if err != nil {
				slog.Error("Error getting telemetry data for server %d: %v", server.Port, err)
				continue
			}

			if len(allTelemetryData) == 0 {
				slog.Warn("No data found for server %d. Skipping replication.\n", server.Port)
				continue
			}

			url := fmt.Sprintf("%s/replicate", server.Address)
			payload, err := json.Marshal(allTelemetryData)
			if err != nil {
				slog.Error("Error marshalling data: %v", err)
				continue
			}

			resp, err := http.Post(url, "application/json", bytes.NewBuffer(payload))
			if err != nil {
				slog.Error("Error sending replication data to server %s: %v", server.Address, err)
				continue
			}

			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				slog.Error("Failed to replicate data to server %s. Status code: %d", server.Address, resp.StatusCode)
				continue
			}

			slog.Info("Data replicated to local server %d", server.Port)
		}
	}

	return nil
}

func PullReplication(database *db.DB, cfg *config.GlobalConfig) error {
	// Logic for pull replication
	log.Println("Pull replication logic here")

	for _, server := range cfg.LocalServers {
		url, err := url2.JoinPath(server.Address, "/replicate")
		if err != nil {
			slog.Error("Error joining URL: %v", err)
			continue
		}

		resp, err := http.Get(url)
		if err != nil {
			slog.Error("Error connecting to server %s: %v", server.Address, err)
			continue
		}

		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			slog.Error("Failed to get replication data from server %s. Status code: %d", server.Address, resp.StatusCode)
			continue
		}

		var data []models.DataEntry
		err = json.NewDecoder(resp.Body).Decode(&data)
		if err != nil {
			slog.Error("Error decoding replication data: %v", err)
			continue
		}

		err = database.InsertDataIntoDB(data)
		if err != nil {
			slog.Error("Error inserting replication data into DB: %v", err)
			continue
		}

		slog.Info("Data replicated from local server %d", server.Port)
	}

	return nil
}
