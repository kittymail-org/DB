package testutil

import (
	"testing"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func GetTestDB(t *testing.T) *gorm.DB {
	// TODO Load DSN from environment
	db, err := gorm.Open(postgres.Open("host=localhost user=APP password=APP dbname=APP port=5432 sslmode=disable"), &gorm.Config{
		DryRun:               false,
		DisableAutomaticPing: true,
		Logger:               logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to open test database: %v", err)
	}
	return db
}
