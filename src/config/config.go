package config

import "os"

// TODO Read DSN from environment
const defaultDSN = "host=localhost user=APP password=APP dbname=APP port=5432 sslmode=disable TimeZone=Europe/Warsaw" //ikik

type Config struct {
	Address  string
	Database Database
}

type Database struct {
	DSN string
}

func Load() Config {
	return Config{
		Address: getenv("ADDRESS", ":8081"),
		Database: Database{
			DSN: getenv("DATABASE_DSN", defaultDSN),
		},
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
