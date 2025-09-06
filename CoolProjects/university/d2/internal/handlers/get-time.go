package handlers

import (
	"encoding/json"
	"golang.org/x/exp/slog"
	"net/http"
	"time"
)

func GetCurrTime(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if err := recover(); err != nil {
			slog.Warn("Failed to get current time: ", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}()

	dateTime := time.Now()
	slog.Info("Current time: %v", dateTime)

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dateTime); err != nil {
		slog.Warn("Failed to encode time: ", err)
		http.Error(w, "Failed to get current time", http.StatusInternalServerError)
	}
}
