package logger

import (
	"fmt"
	"golang.org/x/exp/slog"
	"io"
	"os"
	"path/filepath"
)

func InitLogger() *slog.Logger {
	// Create a log file
	logDirectory := filepath.Join(".", "assets", "logs")
	if err := os.MkdirAll(logDirectory, os.ModePerm); err != nil {
		fmt.Printf("Failed to create log directory: %v\n", err)
		os.Exit(1)
	}
	logFile, err := os.OpenFile(filepath.Join(logDirectory, "logs.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		fmt.Printf("Failed to open log file: %v\n", err)
		os.Exit(1)
	}
	multiWriter := io.MultiWriter(logFile, os.Stdout)

	// Set up the logger to use the multi-writer
	logger := slog.New(slog.NewTextHandler(multiWriter, nil))

	// Set as default logger
	slog.SetDefault(logger)
	return logger
}
