package handlers

import (
	"net/http"

	"kittymail-database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := db.Create(&user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "User registered successfully", "Id": user.ID})
	}
}

type SearchEmailsRequest struct {
	Email string `json:"search" binding:"required"`
}

func IfExistsEmails(db *gorm.DB) gin.HandlerFunc {
	// @Summary Check if an email exists in database
	// @Param Email body SearchEmailsRequest true "Email to search for"
	// @Success 200 map[string]bool
	// @Failure 400 map[string]string
	// @Failure 500 map[string]string
	// @Router /user/exists [post]
	return func(c *gin.Context) {
		var req SearchEmailsRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var users []models.User
		if err := db.Where("email = ?", req.Email).Find(&users).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		if len(users) > 0 { // IDK how it could be more than 1, but just in case
			c.JSON(http.StatusOK, gin.H{"exists": true})
			return
		}
		if len(users) == 0 {
			c.JSON(http.StatusOK, gin.H{"exists": false})
			return
		}
	}
}

type DeleteUserRequest struct {
	Id int `json:"id" binding:"required"`
}

func DeleteUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var id DeleteUserRequest
		if err := c.ShouldBindJSON(&id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		var remove_user models.User
		err := db.Where("id = ?", id.Id).First(&remove_user).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		db.Find(&remove_user)
		
		if err := db.Unscoped().Delete(&remove_user).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "User deleted successfully"})
	}
}