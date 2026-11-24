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

type CreateUserRequest struct {
	Name     string `json:"name"`
	Password []byte `json:"password"`
}

// @Summary Register a new user
// @Tags User
// @Param User body CreateUserRequest true "User to register"
// @Success 201 {object} map[string]any
// @Failure 400 "Missing Arguments"
// @Failure 406 "Email already exists"
// @Failure 500 "Could not create user"
// @Router /user/register [post]
func (h *Handlers) RegisterUser(c *gin.Context) {
	var user models.User
	if err := c.BindJSON(&user); err != nil || user.Name == "" {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	if err := h.DB.Create(&user).Error; err != nil {
		if isDuplicateKeyError(err) {
			c.JSON(http.StatusNotAcceptable, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusCreated, nil)
}

type GetUserResponse struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Password []byte `json:"password"`
}

// @Summary Get a user
// @Tags User
// @Param Name query string true "Name of the user to get"
// @Success 200 {object} GetUserResponse "Returns the user data"
// @Failure 400 "Missing arguments"
// @Failure 404 "User not found"
// @Failure 500 "Could not retrieve user"
// @Router /user/get [get]
func (h *Handlers) GetUser(c *gin.Context) {
	name := c.Query("Name")

	var user models.User
	if err := h.DB.Where("name = ?", name).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, nil)
			return
		}

		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, GetUserResponse{ID: user.ID, Name: user.Name, Password: user.Password})
}

// @Summary Check if name exists
// @Tags User
// @Param name path string ture "name to check"
// @Success 200 "field name_exists with bool. True - exists, False - doesnt"
// @Failure 500 "Internal server error"
// @Router /user/exists/{name} [get]
func (h *Handlers) ExistsUser(c *gin.Context) {
	name := c.Param("name")

	err := h.DB.Where("name = ?", name).First(&models.User{}).Error
	if err == gorm.ErrRecordNotFound {
		c.JSON(http.StatusOK, gin.H{"name_exists": false})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"name_exists": true})
}

// @Summary Delete a user
// @Tags User
// @Param UserID path uint true "User ID"
// @Success 202
// @Failure 400 "Missing arguments"
// @Failure 404 "User not found"
// @Failure 500 "Could not delete user"
// @Router /user/delete/{UserID} [delete]
func (h *Handlers) DeleteUser(c *gin.Context) {
	userID := c.Param("userID")
	var removeUser models.User
	err := h.DB.Where("id = ?", userID).First(&removeUser).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	h.DB.Find(&removeUser)

	// Unscoped to bypass soft delete
	if err := h.DB.Unscoped().Delete(&removeUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusAccepted, nil)
}
