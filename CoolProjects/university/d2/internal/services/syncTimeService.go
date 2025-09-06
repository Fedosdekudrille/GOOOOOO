package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"golang.org/x/exp/slog"
)

type jsonTime struct {
	Time time.Time `json:"time"`
}

// SyncTime fetches the current time from the main server, calculates the time difference, and logs the correction.
func SyncTime(address string) error {
	// Fetch the current time from the main server
	resp, err := http.Get(fmt.Sprintf("%s/getCurrTime", address))
	if err != nil {
		slog.Error("Failed to fetch current time from main server", err)
		return fmt.Errorf("failed to fetch current time from main server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		slog.Error("Non-OK HTTP status received", resp.StatusCode)
		return fmt.Errorf("non-OK HTTP status received: %s", resp.Status)
	}

	var serverTime jsonTime
	if err = json.NewDecoder(resp.Body).Decode(&serverTime); err != nil {
		slog.Error("Failed to decode server response", err)
		return fmt.Errorf("failed to decode server response: %w", err)
	}

	// Calculate the time difference
	localTime := time.Now()
	timeDifference := localTime.Sub(serverTime.Time)

	// Log the time difference
	slog.Info("Time synchronization correction",
		"main_server", address,
		"time_difference_ms", timeDifference.Milliseconds())

	return nil
}
