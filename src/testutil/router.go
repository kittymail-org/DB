package testutil

import (
	"kittymail-database/handlers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TODO Load only required endpoint?

func GetTestRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	handlers := handlers.NewHandlers(db)
	handlers.Load(router)
	return router
}
