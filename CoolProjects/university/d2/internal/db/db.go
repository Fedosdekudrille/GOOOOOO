package db

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/fedosdekudrille/distributed-system/config"
	_ "github.com/lib/pq"
	"golang.org/x/exp/slog"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"strconv"
	"time"

	"github.com/fedosdekudrille/distributed-system/models"
)

type DB struct {
	*gorm.DB
}

var Database *DB = &DB{}

// OpenConnection initializes the database connection
func (db *DB) OpenConnection(serverConfig config.ServerConfig) error {
	var err error
	err = createDatabaseIfNotExists(serverConfig)
	if err != nil {
		slog.Error("Failed to create database", err)
		return err
	}
	db.DB, err = gorm.Open(postgres.Open(serverConfig.Dsn+" dbname="+serverConfig.DBName), &gorm.Config{})
	if err != nil {
		slog.Error("Failed to connect to database", err)
		return err
	}
	err = db.AutoMigrate(&models.DataEntry{})
	if err != nil {
		slog.Error("Failed to migrate database", err)
		return err
	}
	return nil
}

// CloseConnection closes the database connection
func (db *DB) CloseConnection() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// InsertDataIntoDB inserts data into the database
func (db *DB) InsertDataIntoDB(dataArray []models.DataEntry) error {
	for _, data := range dataArray {
		var existingData models.DataEntry
		result := db.Where("server_number = ? AND cl_num = ? AND random_number = ?", data.ServerNumber, data.ClNum, data.RandomNumber).First(&existingData)
		if result.Error != nil && result.Error != gorm.ErrRecordNotFound {
			return result.Error
		}

		if result.RowsAffected == 0 {
			newData := models.DataEntry{
				DateTime:     time.Now(),
				ServerNumber: data.ServerNumber,
				ClNum:        data.ClNum,
				RandomNumber: data.RandomNumber,
			}
			result = db.Create(&newData)
			if result.Error != nil {
				slog.Error("Error inserting data into database:", result.Error)
				return result.Error
			}
			slog.Info("Generated and added new data: server_number=%d, cl_num=%d, random_number=%d", data.ServerNumber, data.ClNum, data.RandomNumber)
		} else {
			slog.Warn("Data already exists: server_number=" + strconv.Itoa(data.ServerNumber) + ", cl_num=" + strconv.Itoa(data.ClNum) + ", random_number=" + strconv.Itoa(data.RandomNumber))
		}
	}
	return nil
}

// GetAllTelemetryData retrieves all telemetry data from the database
func (db *DB) GetAllTelemetryData(serverNumber int) ([]models.DataEntry, error) {
	var allData []models.DataEntry
	result := db.Where("server_number = ?", serverNumber).Find(&allData)
	if result.Error != nil {
		slog.Error("Error retrieving data from database: %v", result.Error)
		return nil, result.Error
	}
	return allData, nil
}

// GetAllDataFromDB retrieves all data from the database
func (db *DB) GetAllDataFromDB() ([]models.DataEntry, error) {
	var allData []models.DataEntry
	result := db.Find(&allData)
	if result.Error != nil {
		return nil, result.Error
	}

	if len(allData) == 0 {
		slog.Warn("No data found in the database")
	}

	return allData, nil
}

func createDatabaseIfNotExists(serverConfig config.ServerConfig) error {
	// Connect to the default database to create the target database
	db, err := sql.Open("postgres", serverConfig.Dsn)
	if err != nil {
		return errors.New("failed to connect to default database: " + err.Error())
	}
	defer db.Close()

	// Check if the database exists
	var exists bool
	err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)", serverConfig.DBName).Scan(&exists)
	if err != nil {
		return errors.New("failed to check if database exists: " + err.Error())
	}

	// Create the database if it does not exist
	if !exists {
		_, err := db.Exec(fmt.Sprintf("CREATE DATABASE %s", serverConfig.DBName))
		if err != nil {
			return errors.New("failed to create database:" + err.Error())
		}
		slog.Info("Created database ", serverConfig.DBName)
	}

	return nil
}
