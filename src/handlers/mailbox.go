package handlers

import (
	"kittymail-database/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// func (h *Handlers) CreateMailbox(c *gin.Context) {

// }

func (h *Handlers) GetMailboxes(c *gin.Context) {
	type request struct {
		UserID uint `json:"userID"`
	}

	var req request
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	var res []models.Mailbox
	if err := h.DB.Where("owner = ?", req.UserID).Find(&res).Error; err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *Handlers) MailboxInfo(c *gin.Context) {
	id := c.Param("id")

	var res models.Mailbox
	if err := h.DB.Where("id = ?", id).First(&res).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	c.JSON(http.StatusOK, res)
}
