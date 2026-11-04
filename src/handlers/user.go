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
// @Success 201 {object} map[string]any
// @Failure 400 "Missing Arguments"
// @Failure 406 "Email already exists"
// @Failure 500 "Could not create user"
// @Router /user/register [post]
func (h *Handlers) RegisterUser(c *gin.Context) {
	var user models.User
	if err := c.BindJSON(&user); err != nil {
		return
	}

	if err := h.DB.Create(&user).Error; err != nil {
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusNotAcceptable, gin.H{})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	c.JSON(http.StatusOK, gin.H{"Id": user.ID})
}

type SearchEmailsRequest struct {
	Email string `json:"search" binding:"required"`
}

type SearchEmailsResponse struct {
	Exists bool `json:"exists"`
}

// @Summary Check if an email exists in database
// @Param Email body SearchEmailsRequest true "Email to search for"
// @Success 200 {object} SearchEmailsResponse "Searched Emails"
// @Failure 400 {object} "Missing arugments"
// @Failure 500 {object} "Failed to look up emails"
// @Router /user/exists [post]
func (h *Handlers) IfExistsEmails(c *gin.Context) {
	var req SearchEmailsRequest
	if err := c.BindJSON(&req); err != nil {
		return
	}

	var users []models.User
	if err := h.DB.Where("email = ?", req.Email).Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{})
		return
	}

	if len(users) > 0 { // IDK how it could be more than 1, but just in case
		c.JSON(http.StatusOK, SearchEmailsResponse{Exists: true})
		return
	}
	if len(users) == 0 {
		c.JSON(http.StatusOK, SearchEmailsResponse{Exists: false})
		return
	}
}

type DeleteUserRequest struct {
	Id int `json:"id" binding:"required"`
}

// @Summary Delete a user
// @Param request body DeleteUserRequest true "User ID"
// @Success 202
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /user/delete [delete]
func (h *Handlers) DeleteUser(c *gin.Context) {
	var id DeleteUserRequest
	if err := c.ShouldBindJSON(&id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var remove_user models.User
	err := h.DB.Where("id = ?", id.Id).First(&remove_user).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	h.DB.Find(&remove_user)

	if err := h.DB.Unscoped().Delete(&remove_user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{})
}

