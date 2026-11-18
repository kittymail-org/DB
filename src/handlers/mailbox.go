package handlers

import (
	"kittymail-database/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type reqCreateMailbox struct {
	OwnerID int    `json:"owner_id" binding:"required"`
	Name    string `json:"name" binding:"required"`
}

// @Summary Creates a new mailbox
// @Tags Mailbox
// @Param Mailbox body reqCreateMailbox true "Owner of the mailbox & addres"
// @Success 201 "Returns mailbox id"
// @Failure 404 "Owner not found"
// @Failure 409 "Address already exists"
// @Failure 422 "Invalid request body or field addres contains @"
// @Failure 500 "Internal server error"
// @Router /mailbox/create [post]
func (h *Handlers) CreateMailbox(c *gin.Context) {
	var req reqCreateMailbox
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, nil)
		return
	}

	// Checking if provided data makes sens
	// TODO: Maybe add reqex to Adress?
	if strings.Contains(req.Name, "@") || req.Name == "" || req.OwnerID <= 0 {
		c.JSON(http.StatusUnprocessableEntity, nil)
		return
	}

	mailbox := models.Mailbox{
		Owner: uint(req.OwnerID),
		Name:  req.Name,
	}

	err := h.DB.Transaction(func(tx *gorm.DB) error {
		// Checking if Owner exists
		var owner models.User
		if err := tx.First(&owner, req.OwnerID).Error; err != nil {
			return err
		}

		// Checking if address doesnt exists
		var existing models.Mailbox
		err := tx.Where("name = ?", mailbox.Name).First(&existing).Error
		if err == nil {
			return gorm.ErrDuplicatedKey
		}
		if err != gorm.ErrRecordNotFound {
			return err
		}

		return tx.Create(&mailbox).Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Owner not found"})
			return
		}
		if err == gorm.ErrDuplicatedKey {
			c.JSON(http.StatusConflict, gin.H{"error": "Name already exists"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": mailbox.ID})
}

type Mailbox struct {
	ID          uint   `json:"id"`
	OwnerID     uint   `json:"owner_id"`
	Name        string `json:"name"`
	UIDNext     uint32 `json:"uidnext"`
	UIDValidity uint32 `json:"uidvalidity"`
}

// @Summary Return all mailboxes of a given user
// @Tags Mailbox
// @Param UserID path uint true "The owner of the mailboxes"
// @Success 200 {array} Mailbox "List of mailboxes"
// @Failure 500 "Failed to get mailbox information"
// @Router /mailbox/list/{UserID} [get]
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

// @Summary Get Mailbox data
// @Tags Mailbox
// @Param id path int true "Mailbox ID"
// @Success 200 {object} Mailbox "Mailbox object"
// @Failure 400 "Invalid mailbox ID"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Internal server error"
// @Router /mailbox/info/{id} [get]
func (h *Handlers) MailboxInfo(c *gin.Context) {
	id := c.Param("id")
	_, err := strconv.Atoi(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	var res models.Mailbox
	if err := h.DB.Where("id = ?", id).First(&res).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}
	response := Mailbox{res.ID, res.Owner, res.Name, res.UIDNext, res.UIDValidity}
	c.JSON(http.StatusOK, response)
}
