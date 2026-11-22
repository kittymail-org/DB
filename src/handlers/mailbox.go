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

type mailboxResponse struct {
	ID          uint   `json:"id"`
	OwnerID     uint   `json:"owner_id"`
	Name        string `json:"name"`
	UIDNext     uint32 `json:"uidnext"`
	UIDValidity uint32 `json:"uidvalidity"`
	NumOfMails  int64  `json:"num_of_mails"`
}

// @Summary Return all mailboxes of a given user
// @Tags Mailbox
// @Param UserID path uint true "The owner of the mailboxes"
// @Success 200 {array} mailboxResponse "List of mailboxes"
// @Failure 500 "Failed to get mailbox information"
// @Router /mailbox/list/{UserID} [get]
func (h *Handlers) GetMailboxes(c *gin.Context) {
	userID := c.Param("UserID")
	var resp []models.Mailbox
	if err := h.DB.Where("owner = ?", userID).Find(&resp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, nil)
		return
	}

	var result []mailboxResponse
	for _, m := range resp {
		var mails int64
		if err := h.DB.Where("mailbox_id = ?", m.ID).Find(&models.MailToMailbox{}).Count(&mails).Error; err != nil {
			c.JSON(http.StatusInternalServerError, nil)
			return
		}
		result = append(result, mailboxResponse{m.ID, m.Owner, m.Name, m.UIDNext, m.UIDValidity, mails})
	}

	c.JSON(http.StatusOK, result)
}

type mailbox struct {
	ID          uint   `json:"id"`
	OwnerID     uint   `json:"owner_id"`
	Name        string `json:"name"`
	UIDNext     uint32 `json:"uidnext"`
	UIDValidity uint32 `json:"uidvalidity"`
}

// @Summary Get Mailbox data
// @Tags Mailbox
// @Param id path int true "Mailbox ID"
// @Success 200 {object} mailbox "Mailbox object"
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
	response := mailbox{res.ID, res.Owner, res.Name, res.UIDNext, res.UIDValidity}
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

type copyRequest struct {
	CurMailboxId uint `json:"current_mailbox_id"`
	RecMailboxId uint `json:"reciving_mailbox_id"`
	MailId       uint `json:"mail_id"`
}

// @Summary Copies relation mail-mailbox to another mailbox
// @Tags Mailbox
// @Param Mailbox body copyRequest true "IDs of current mailbox, receiving mailbox, and mail"
// @Success 202
// @Failure 400 "Bad request"
// @Failure 404 "Mailbox or mail to mailbox relation not found"
// @Failure 500 "Internal server error"
// @Router /mailbox/copy-mail [post]
func (h *Handlers) CopyMailToAnotherMailbox(c *gin.Context) {
	var req copyRequest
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

	c.JSON(http.StatusAccepted, nil)
}

type mailboxFlagRequest struct {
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
func (h *Handlers) SetMailboxFlags(c *gin.Context) {
	var req mailboxFlagRequest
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

// @Summary Returns list of flags corresponding to specific mail and mailbox
// @Tags Mailbox
// @Param mail_id path int true "Mail ID"
// @Param mailbox_id path int true "Mailbox ID"
// @Success 200 {array} flagResponse "Mail flags"
// @Failure 404 "Mail-to-mailbox relationship not found"
// @Failure 500 "Internal server error"
// @Router /mailbox/flags/{mailbox_id} [get]
func (h *Handlers) GetMailboxFlags(c *gin.Context) {
	mailboxId, err := strconv.Atoi(c.Param("mailbox_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mailbox ID is invalid"})
		return
	}

	var mailbox models.Mailbox
	if err := h.DB.Where("id = ?", mailboxId).First(&mailbox).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "mail to mailbox not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, mailbox.Flags)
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
