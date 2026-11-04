// @title Kittymail API
// @version 1.0
// @BasePath /
package main

import (
	"log"

	"kittymail-database/config"
	"kittymail-database/database"
	"kittymail-database/handlers"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "kittymail-database/docs"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}
	log.Println("Database migrated successfully")

	router := gin.Default()
	handlers := handlers.NewHandlers(db)
	handlers.Load(router)

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	if err := router.Run(cfg.Address); err != nil {
		log.Fatalf("Failed to run server: %v", err)
	}
}
