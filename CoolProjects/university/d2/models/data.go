package models

import "time"

// DataEntry represents an entry in the database
type DataEntry struct {
	ID           uint      `gorm:"primaryKey"`
	DateTime     time.Time `gorm:"not null"`
	ServerNumber int       `gorm:"not null"`
	ClNum        int       `gorm:"not null"`
	RandomNumber int       `gorm:"not null"`
}
