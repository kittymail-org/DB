package main

import (
	"log"

	"kittymail-database/src/config"
	"kittymail-database/src/database"
	"kittymail-database/src/router"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
	log.Println("Database migrated successfully")

	r := router.New(db)
	if err := r.Run(cfg.Address); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
