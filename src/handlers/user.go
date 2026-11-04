package handlers

import (
	"errors"
	"net/http"
	"strings"

	"kittymail-database/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func isDuplicateKeyError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "already exists")
}

// @Summary Register a new user
// @Param user body models.User true "User to register"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /user/register [post]
func RegisterUser(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if err := db.Create(&user).Error; err != nil {
			if isDuplicateKeyError(err) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Email already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"Id": user.ID})
	}
}

type SearchEmailsRequest struct {
	Email string `json:"search" binding:"required"`
}

// @Summary Check if an email exists in database
// @Param Email body SearchEmailsRequest true "Email to search for"
// @Success 200 {object} map[string]bool
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /user/exists [post]
func IfExistsEmails(db *gorm.DB) gin.HandlerFunc {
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

// @Summary Delete a user
// @Param request body DeleteUserRequest true "User ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /user/delete [delete]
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