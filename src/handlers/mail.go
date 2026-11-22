package handlers

import (
	"errors"
	"kittymail-database/models"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func truncateTime(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}

	truncated := t.Truncate(time.Microsecond)
	return &truncated
}

type MailRequest struct {
	From        string     `json:"from" binding:"required"`
	To          []string   `json:"to" binding:"required"`
	Raw         []byte     `json:"raw"`
	Flags       []string   `json:"flags"`
	MailboxID   uint       `json:"mailbox_id" binding:"required"`
	ScheduledAt *time.Time `json:"scheduled_at"`
}

type StoreMailResponse struct {
	Message string `json:"message"`
	ID      uint   `json:"id"`
	UID     uint32 `json:"uid"`
}

// @Summary Store a mail in the database by mailboxId
// @Tags Mail
// @Param Mail body MailRequest true "Mail to store"
// @Success 202 {object} StoreMailResponse "Returns id and uid of the mail"
// @Failure 400 "Invalid request body"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Could not store mail"
// @Router /mail/create [post]
func (h *Handlers) StoreMail(c *gin.Context) {
	var mail MailRequest
	if err := c.BindJSON(&mail); err != nil {
		return
	}

	var assignedUID uint32
	var stored models.Mail
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var mailbox models.Mailbox
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&mailbox, mail.MailboxID).Error; err != nil {
			return err
		}

		assignedUID = mailbox.UIDNext
		mailbox.UIDNext++
		if err := tx.Save(&mailbox).Error; err != nil {
			return err
		}

		stored = models.Mail{
			From:        mail.From,
			To:          mail.To,
			Raw:         mail.Raw,
			ScheduledAt: truncateTime(mail.ScheduledAt),
		}
		if err := tx.Create(&stored).Error; err != nil {
			return err
		}
		return tx.Create(&models.MailToMailbox{
			MailID:    stored.ID,
			MailboxID: mailbox.ID,
			UID:       assignedUID,
		}).Error
	})
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mailbox not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, StoreMailResponse{Message: "Mail stored successfully", ID: stored.ID, UID: assignedUID})
}

type MailRequestByAdress struct {
	From        string     `json:"from" binding:"required"`
	To          []string   `json:"to" binding:"required"`
	Raw         []byte     `json:"raw"`
	Flags       []string   `json:"flags"`
	ScheduledAt *time.Time `json:"scheduled_at"`
}

// @Summary Store a mail in the database by adresses
// @Tags Mail
// @Param Mail body MailRequestByAdress true "Mail to store"
// @Success 202 "Returns ids and uids of the mails"
// @Failure 400 "Invalid request body"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Could not store mail"
// @Router /mail/create-by-adress [post]
func (h *Handlers) StoreMailByAdress(c *gin.Context) {
	var request MailRequestByAdress
	if err := c.BindJSON(&request); err != nil {
		return
	}
	if len(request.To) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one recipient is required"})
		return
	}

	var storedUID []uint32
	var storedIDs []uint
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		seen := make(map[string]struct{}, len(request.To))
		for _, name := range request.To {
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}

			var mailbox models.Mailbox
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Joins("JOIN users ON users.id = mailboxes.owner").Where("users.name = ?", name).First(&mailbox).Error; err != nil {
				return err
			}
			assignedUID := mailbox.UIDNext
			mailbox.UIDNext++
			if err := tx.Save(&mailbox).Error; err != nil {
				return err
			}

			stored := models.Mail{
				From:        request.From,
				To:          request.To,
				Raw:         request.Raw,
				ScheduledAt: truncateTime(request.ScheduledAt),
			}
			if err := tx.Create(&stored).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.MailToMailbox{MailID: stored.ID, MailboxID: mailbox.ID, UID: assignedUID}).Error; err != nil {
				return err
			}
			storedIDs = append(storedIDs, stored.ID)
			storedUID = append(storedUID, assignedUID)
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
	c.JSON(http.StatusAccepted, gin.H{"message": "Mail stored successfully", "ids": storedIDs, "uids": storedUID})
}

type mailResponse struct {
	ID          uint       `json:"id"`
	UID         uint       `json:"uid"`
	From        string     `json:"from"`
	To          []string   `gorm:"serializer:json" json:"to"`
	Raw         []byte     `json:"raw"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	Flags       []string   `gorm:"serializer:json" json:"flags"`
	CreatedAt   time.Time  `json:"created_at"`
}

// @Summary Get mail in a mailbox
// @Tags Mail
// @Param mailboxID path uint true "Mailbox ID"
// @Param offset path int true "Number of mails to skip"
// @Param limit path int true "Maximum number of mails to return"
// @Success 200 {array} mailResponse "List of mails"
// @Failure 400 "Mailbox ID, offset, or limit is invalid"
// @Router /mail/list/{mailboxID}/{offset}/{limit} [GET]
func (h *Handlers) GetMails(c *gin.Context) {
	mailboxID, err := strconv.Atoi(c.Param("mailboxID"))
	if err != nil || mailboxID < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mailbox ID is invalid"})
		return
	}
	offset, err := strconv.Atoi(c.Param("offset"))
	if err != nil || offset < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Offset is not a number"})
		return
	}
	limit, err := strconv.Atoi(c.Param("limit"))
	if err != nil || limit < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Limit is not a number"})
		return
	}

	var mails []mailResponse
	if err := h.DB.Model(&models.Mail{}).
		Select("mails.*, mail_to_mailboxes.uid").
		Joins("JOIN mail_to_mailboxes ON mail_to_mailboxes.mail_id = mails.id").
		Where("mail_to_mailboxes.mailbox_id = ?", mailboxID).
		Order("mails.id ASC").
		Offset(offset).
		Limit(limit).
		Find(&mails).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []mailResponse
	for _, mail := range mails {
		response = append(response, mailResponse{
			ID:          mail.ID,
			UID:         mail.UID,
			From:        mail.From,
			To:          mail.To,
			Raw:         mail.Raw,
			ScheduledAt: mail.ScheduledAt,
			Flags:       mail.Flags,
			CreatedAt:   mail.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Get information about a specific mail
// @Tags Mail
// @Param mailID path uint true "Mail ID"
// @Success 200 {object} mailResponse "Mail struct"
// @Failure 404 "ID Not Found"
// @Failure 400 "Invalid mail ID"
// @Failure 500 "Internal Server Error"
// @Router /mail/info/{mailID} [GET]
func (h *Handlers) GetMailInfo(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("mailID"))
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mail ID is invalid"})
		return
	}

	var mail models.Mail
	if err := h.DB.First(&mail, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Mail not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	response := mailResponse{
		ID:          mail.ID,
		From:        mail.From,
		To:          mail.To,
		Raw:         mail.Raw,
		ScheduledAt: mail.ScheduledAt,
		CreatedAt:   mail.CreatedAt,
	}
	c.JSON(http.StatusOK, response)
}

type flagsRequest struct {
	MailID    uint     `json:"mail_id"`
	MailboxID uint     `json:"mailbox_id"`
	Flags     []string `gorm:"serializer:json" json:"flags"`
}

// @Summary Set Flags for specific mail to mailbox relation
// @Tags Mail
// @Param Mail body flagsRequest true "List of flags to set and ids of mail and mailbox"
// @Success 201
// @Failure 400 "Invalid body"
// @Failure 404 "Couldnt find mail or mailbox id, as described in response"
// @Failure 500 "Internal server error"
// @Router /mail/set-flags [patch]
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

// @Summary Returns list of flags corresponding to specific mail and mailbox
// @Tags Mail
// @Param mail_id path int true "Mail ID"
// @Param mailbox_id path int true "Mailbox ID"
// @Success 200 {object} flagsResponse "Mail flags"
// @Failure 404 "Mail-to-mailbox relationship not found"
// @Failure 500 "Internal server error"
// @Router /mail/flags/{mail_id}/{mailbox_id} [get]
func (h *Handlers) GetFlags(c *gin.Context) {
	mailId, err := strconv.Atoi(c.Param("mail_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mail ID is invalid"})
		return
	}

	mailboxId, err := strconv.Atoi(c.Param("mailbox_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mailbox ID is invalid"})
		return
	}

	var relation models.MailToMailbox
	if err := h.DB.Where("mail_id = ? AND mailbox_id = ?", mailId, mailboxId).First(&relation).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "mail to mailbox not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, flagsResponse{relation.Flags})
}

// @Summary Returns all Mails with Scheduled send time
// @Tags Mail
// @Param limit path int true "Limit request size"
// @Success 200 {array} mailResponse "List of all mails with scheduled_at not null"
// @Failure 400 "Limit not a number"
// @Failure 500 "Internal server error"
// @Router /mail/scheduled-mails/{limit} [get]
func (h *Handlers) GetScheduledMails(c *gin.Context) {
	limit, err := strconv.Atoi(c.Param("limit"))
	if err != nil {
		c.JSON(http.StatusBadRequest, nil)
		return
	}

	var mails []models.Mail
	if err := h.DB.Where("scheduled_at IS NOT NULL").Limit(limit).Find(&mails).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []mailResponse
	for _, mail := range mails {
		response = append(response, mailResponse{
			ID:          mail.ID,
			From:        mail.From,
			To:          mail.To,
			Raw:         mail.Raw,
			ScheduledAt: mail.ScheduledAt,
			CreatedAt:   mail.CreatedAt,
		})
	}

	c.JSON(http.StatusOK, response)
}

// @Summary Remove Mail from database
// @Tags Mail
// @Param mailID path uint true "Mail ID"
// @Success 202 "Mail deleted"
// @Failure 400 "Invalid mail ID"
// @Failure 404 "Mail not found"
// @Failure 500 "Internal server error"
// @Router /mail/delete/{mailID} [delete]
func (h *Handlers) DeleteMail(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("mailID"))
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Mail ID is invalid"})
		return
	}

	err = h.DB.Transaction(func(tx *gorm.DB) error {
		var mail models.Mail
		if err := tx.First(&mail, id).Error; err != nil {
			return err
		}
		if err := tx.Where("mail_id = ?", mail.ID).Delete(&models.MailToMailbox{}).Error; err != nil {
			return err
		}
		return tx.Delete(&mail).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Mail not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"message": "Mail deleted Successfully"})
}
