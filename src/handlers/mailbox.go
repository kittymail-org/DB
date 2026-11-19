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

		return tx.Create(&mailbox).Error
	})
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Owner not found"})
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

type nameRequest struct {
	Name       string `json:"name"`
	Mailbox_id uint   `json:"mailbox_id"`
}

// @Summary Change mailbox name
// @Tags Mailbox
// @Param Mailbox body nameRequest true "Name and mailbox id"
// @Success 202
// @Failure 400 "Bad request"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Internal server error"
// @Router /mailbox/set-name [patch]
func (h *Handlers) SetName(c *gin.Context) {
	var req nameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	var mailbox models.Mailbox
	if err := h.DB.Where("id = ?", req.Mailbox_id).First(&mailbox).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	mailbox.Name = req.Name
	if err := h.DB.Save(&mailbox).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, nil)
}

type flagsRequest struct {
	MailID    uint     `json:"mail_id"`
	MailboxID uint     `json:"mailbox_id"`
	Flags     []string `gorm:"serializer:json" json:"flags"`
}

// @Summary Set Flags for specific mail to mailbox relation
// @Tags Mailbox
// @Param Mailbox body flagsRequest true "List of flags to set and ids of mail and mailbox"
// @Success 201
// @Failure 400 "Invalid body"
// @Failure 404 "Couldnt find mail or mailbox id, as described in response"
// @Failure 500 "Internal server error"
// @Router /mailbox/set-flags [patch]
func (h *Handlers) SetFlags(c *gin.Context) {
	var req flagsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	var mail models.Mail
	if err := h.DB.First(&mail, req.MailID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mail not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	var mailbox models.Mailbox
	if err := h.DB.Where("id = ?", req.MailboxID).First(&mailbox).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mailbox not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var res models.MailToMailbox
	if err := h.DB.Where("mailbox_id = ? AND mail_id = ?", req.MailboxID, req.MailID).First(&res).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mail to mailbox relation not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.DB.Model(&models.MailToMailbox{}).
		Where("mailbox_id = ? AND mail_id = ?", req.MailboxID, req.MailID).
		Select("Flags").
		Updates(&models.MailToMailbox{Flags: req.Flags}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, nil)
}
