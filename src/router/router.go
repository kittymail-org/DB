package router

import (
	"kittymail-database/handlers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "kittymail-database/docs"
)

func New(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	{
		user := r.Group("/user")
		user.POST("/register", handlers.RegisterUser(db))
		user.DELETE("/delete", handlers.DeleteUser(db))
		user.POST("/exists", handlers.IfExistsEmails(db))
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
