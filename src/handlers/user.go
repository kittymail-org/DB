package handlers

import (
	"errors"
	"fmt"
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

// TODO Use different param type (this one results in infinite recursion)
// @Summary Register a new user
// @Tags User
// @Param User body models.User true "User to register"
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
			c.JSON(http.StatusNotAcceptable, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"Id": user.ID})
}

// @Summary Check if an email exists in database
// @Tags User
// @Param Email query string true "Email to search for"
// @Success 200 "User exists"
// @Failure 400 "Missing arugments"
// @Failure 404 "User not found"
// @Failure 500 "Failed to look up emails"
// @Router /user/exists [post]
func (h *Handlers) IfExistsEmails(c *gin.Context) {
	email := c.Query("Email")

	var user models.User
	if err := h.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, nil)
}

type GetUserResponse struct {
	ID       uint   `json:"id"`
	Email    string `json:"email"`
	Password []byte `json:"password"`
}

// @Summary Get a user
// @Tags User
// @Param Email query string true "Email of the user to get"
// @Success 200 {object} GetUserResponse "Returns the user data"
// @Failure 400 "Missing arguments"
// @Failure 404 "User not found"
// @Failure 500 "Could not retrieve user"
// @Router /user/get [get]
func (h *Handlers) GetUser(c *gin.Context) {
	email := c.Query("Email")

	fmt.Println(email)

	type result struct {
		ID uint
		Name string
		Email string
		Password []byte
	}

	var user result
	if err := h.DB.Joins("users ON users.id = mailbox.owner").Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, nil)
			return
		}

		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, GetUserResponse{ID: user.ID, Email: user.Name, Password: user.Password})
}

// @Summary Delete a user
// @Tags User
// @Param UserID path uint true "User ID"
// @Success 200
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

	c.JSON(http.StatusOK, nil)
}
