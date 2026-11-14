package handlers

import (
	"kittymail-database/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Mailbox struct {
	ID          uint   `json:"id"`
	OwnerID     uint   `json:"owner_id"`
	Name        string `json:"name"`
	UIDNext     uint32 `json:"uidnext"`
	UIDValidity uint32 `json:"uidvalidity"`
}

// func (h *Handlers) CreateMailbox(c *gin.Context) {

// }

// @Summary Return all mailboxes of a given user
// @Tags Mailbox
// @Param UserID path uint true "The owner of the mailboxes"
// @Success 200 {object} []Mailbox
// @Failure 500 "Failed to get mailbox information"
// @Router /mailbox/list/:UserID [get]
func (h *Handlers) GetMailboxes(c *gin.Context) {
	userID := c.Param("UserID")
	var resp []models.Mailbox
	if err := h.DB.Where("owner = ?", userID).Find(&resp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	var result []Mailbox
	for _, m := range resp {
		result = append(result, Mailbox{m.ID, m.Owner, m.Name, m.UIDNext, m.UIDValidity})
	}

	c.JSON(http.StatusOK, result)
}
