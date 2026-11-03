package router

import (
	"kittymail.org/internal/handlers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	swaggerFiles "github.com/swaggo/files"
    ginSwagger "github.com/swaggo/gin-swagger"

    _ "kittymail.org/docs"
)

func New(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	{
		user := r.Group("/user")
		user.POST("/register", handlers.RegisterUser(db))
		user.DELETE("/delete", handlers.DeleteUser(db))
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
