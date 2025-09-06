package handlers

import (
	"encoding/json"
	"github.com/fedosdekudrille/distributed-system/internal/db"
	"net/http"

	"github.com/fedosdekudrille/distributed-system/models"
	"golang.org/x/exp/slog"
)

// PushReplicationController handles the push replication
func PushReplicationController(w http.ResponseWriter, r *http.Request) {
	var modelData []models.DataEntry

	if err := json.NewDecoder(r.Body).Decode(&modelData); err != nil {
		http.Error(w, "Invalid data format", http.StatusBadRequest)
		slog.Error("Invalid data format", "error", err)
		return
	}

	if err := db.Database.InsertDataIntoDB(modelData); err != nil {
		http.Error(w, "Failed to insert data into database", http.StatusInternalServerError)
		slog.Error("Failed to insert data into database", "error", err)
		return
	}

	slog.Info("Data successfully added to the database")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Data successfully added to the database"})
}

// PullReplicationController handles the pull replication
func PullReplicationController(w http.ResponseWriter, r *http.Request) {
	allData, err := db.Database.GetAllDataFromDB()
	if err != nil {
		http.Error(w, "Failed to retrieve replication data", http.StatusInternalServerError)
		slog.Error("Failed to retrieve replication data", "error", err)
		return
	}

	w.WriteHeader(http.StatusOK)
	if err = json.NewEncoder(w).Encode(allData); err != nil {
		http.Error(w, "Failed to encode response data", http.StatusInternalServerError)
		slog.Error("Failed to encode response data" + err.Error())
	}
}
