package handlers

import (
	"errors"
	"kittymail-database/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CreateMailboxRequest struct {
	OwnerID int    `json:"owner_id" binding:"required"`
	Name    string `json:"name" binding:"required"`
}

type CreateMailboxResponse struct {
	ID uint `json:"id"`
}

// @Summary Creates a new mailbox
// @Tags Mailbox
// @Param Mailbox body CreateMailboxRequest true "Owner of the mailbox & addres"
// @Success 201 {object} CreateMailboxResponse
// @Failure 404 "Owner not found"
// @Failure 422 "Invalid request body or field addres contains @"
// @Failure 500 "Internal server error"
// @Router /mailbox/create [post]
func (h *Handlers) CreateMailbox(c *gin.Context) {
	var req CreateMailboxRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, nil)
		return
	}

	// Checking if provided data makes sense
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

	c.JSON(http.StatusCreated, CreateMailboxResponse{ID: mailbox.ID})
}

type MailboxResponse struct {
	ID         uint     `json:"id"`
	OwnerID    uint     `json:"owner_id"`
	Name       string   `json:"name"`
	UIDNext    uint32   `json:"uidnext"`
	NumOfMails int64    `json:"num_of_mails"`
	Flags      []string `json:"flags"`
}

// @Summary Return all mailboxes of a given user
// @Tags Mailbox
// @Param UserID path uint true "The owner of the mailboxes"
// @Success 200 {array} MailboxResponse "List of mailboxes"
// @Failure 500 "Failed to get mailbox information"
// @Router /mailbox/list/{UserID} [get]
func (h *Handlers) GetMailboxes(c *gin.Context) {
	userID := c.Param("UserID")
	var resp []models.Mailbox
	if err := h.DB.Where("owner = ?", userID).Find(&resp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	var result []MailboxResponse
	for _, m := range resp {
		var mails int64
		if err := h.DB.Where("mailbox_id = ?", m.ID).Find(&models.MailToMailbox{}).Count(&mails).Error; err != nil {
			c.JSON(http.StatusInternalServerError, nil)
			return
		}
		result = append(result, MailboxResponse{m.ID, m.Owner, m.Name, m.UIDNext, mails, m.Flags})
	}

	c.JSON(http.StatusOK, result)
}

type Mailbox struct {
	ID      uint   `json:"id"`
	OwnerID uint   `json:"owner_id"`
	Name    string `json:"name"`
	UIDNext uint32 `json:"uidnext"`
}

type NameRequest struct {
	Name       string `json:"name"`
	Mailbox_id uint   `json:"mailbox_id"`
}

// @Summary Change mailbox name
// @Tags Mailbox
// @Param Mailbox body NameRequest true "Name and mailbox id"
// @Success 202
// @Failure 400 "Bad request"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Internal server error"
// @Router /mailbox/set-name [patch]
func (h *Handlers) SetName(c *gin.Context) {
	var req NameRequest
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

type CopyRequest struct {
	CurMailboxId uint `json:"current_mailbox_id"`
	RecMailboxId uint `json:"reciving_mailbox_id"`
	MailId       uint `json:"mail_id"`
}

// @Summary Copies relation mail-mailbox to another mailbox
// @Tags Mailbox
// @Param Mailbox body CopyRequest true "IDs of current mailbox, receiving mailbox, and mail"
// @Success 201
// @Failure 400 "Bad request"
// @Failure 404 "Mailbox or mail to mailbox relation not found"
// @Failure 500 "Internal server error"
// @Router /mailbox/copy-mail [post]
func (h *Handlers) CopyMailToAnotherMailbox(c *gin.Context) {
	var req CopyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	notFoundMessage := ""
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", req.CurMailboxId).First(&models.Mailbox{}).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				notFoundMessage = "Current mailbox not found"
			}
			return err
		}

		var recivingMailbox models.Mailbox
		if err := tx.Where("id = ?", req.RecMailboxId).First(&recivingMailbox).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				notFoundMessage = "Reciving mailbox not found"
			}
			return err
		}

		var res models.MailToMailbox
		if err := tx.Where("mailbox_id = ? AND mail_id = ?", req.CurMailboxId, req.MailId).First(&res).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				notFoundMessage = "Mail to mailbox relation not found"
			}
			return err
		}

		uid := recivingMailbox.UIDNext
		recivingMailbox.UIDNext++
		if err := tx.Save(&recivingMailbox).Error; err != nil {
			return err
		}

		copy := models.MailToMailbox{
			MailboxID: req.RecMailboxId,
			MailID:    res.MailID,
			UID:       uid,
			Flags:     res.Flags,
		}

		return tx.Create(&copy).Error
	})
	if err != nil {
		if notFoundMessage != "" && errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": notFoundMessage})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, nil)
}

type MailboxFlagRequest struct {
	MailboxID uint     `json:"mailbox_id"`
	Flags     []string `gorm:"serializer:json" json:"flags"`
}

// @Summary Set Flags for specific mailbox
// @Tags Mailbox
// @Param Mailbox body MailboxFlagRequest true "List of flags to set and ids of mail and mailbox"
// @Success 201
// @Failure 400 "Invalid body"
// @Failure 404 "Couldnt find mail or mailbox id, as described in response"
// @Failure 500 "Internal server error"
// @Router /mailbox/set-flags [patch]
func (h *Handlers) SetMailboxFlags(c *gin.Context) {
	var req MailboxFlagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	var res models.Mailbox
	if err := h.DB.Where("id = ?", req.MailboxID).First(&res).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mailbox not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := h.DB.Model(&models.Mailbox{}).
		Where("id = ?", req.MailboxID).
		Select("Flags").
		Updates(&models.Mailbox{Flags: req.Flags}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, nil)
}

// @Summary Delete a mailbox and its mail relations
// @Tags Mailbox
// @Param id path int true "Mailbox ID"
// @Success 202
// @Failure 400 "Invalid mailbox ID"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Internal server error"
// @Router /mailbox/delete/{id} [delete]
func (h *Handlers) DeleteMailbox(c *gin.Context) {

	// TODO: Delete mails that no longer have mailbox connected

	mailboxID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid mailbox ID"})
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", mailboxID).Delete(&models.Mailbox{}).Error; err != nil {
			return err
		}

		if err := tx.Where("mailbox_id = ?", mailboxID).Delete(&models.MailToMailbox{}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mailbox not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, nil)
}
