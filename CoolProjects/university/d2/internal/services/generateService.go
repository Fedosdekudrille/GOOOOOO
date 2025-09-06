package services

import (
	"golang.org/x/exp/slog"
	"math/rand"
	"time"

	"github.com/fedosdekudrille/distributed-system/models"
	"gorm.io/gorm"
)

// GenerateModelData generates data, inserts it into the database, and returns the generated data.
func GenerateModelData(db *gorm.DB, serverNumber int) (*models.DataEntry, error) {
	// Generate random data based on server number
	dateTime := time.Now()
	clNum := rand.Intn(10)
	randomNumber := rand.Intn(101)

	// Create new data instance
	newData := &models.DataEntry{
		DateTime:     dateTime,
		ServerNumber: serverNumber,
		ClNum:        clNum,
		RandomNumber: randomNumber,
	}

	// Insert new data into the database
	if err := db.Create(newData).Error; err != nil {
		return nil, err
	}

	slog.Info("Generated and added new data: ", clNum)
	return newData, nil
}
