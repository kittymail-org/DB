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
	ID        uint   `json:"id"`
	UID       uint32 `json:"uid"`
	MailboxID uint   `json:"mailbox_id"`
}

// @Summary Store a mail in the database by mailboxId
// @Tags Mail
// @Param Mail body MailRequest true "Mail to store"
// @Success 201 {object} StoreMailResponse
// @Failure 400 "Invalid request body"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Could not store mail"
// @Router /mail/create [post]
func (h *Handlers) StoreMail(c *gin.Context) {
	var mail MailRequest
	if err := c.BindJSON(&mail); err != nil {
		return
	}

	var resp StoreMailResponse
	var stored models.Mail
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		var mailbox models.Mailbox
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&mailbox, mail.MailboxID).Error; err != nil {
			return err
		}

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

		resp = StoreMailResponse{
			ID:        stored.ID,
			UID:       mailbox.UIDNext,
			MailboxID: mailbox.ID,
		}
		return tx.Create(&models.MailToMailbox{
			MailID:    stored.ID,
			MailboxID: mailbox.ID,
			UID:       resp.UID,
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
	c.JSON(http.StatusCreated, resp)
}

type MailRequestByAdress struct {
	From        string     `json:"from" binding:"required"`
	To          []string   `json:"to" binding:"required"`
	Raw         []byte     `json:"raw"`
	Flags       []string   `json:"flags"`
	ScheduledAt *time.Time `json:"scheduled_at"`
}

func attachMailToMailbox(tx *gorm.DB, name string, preferredMailbox string, mailID uint, flags []string, seenMailboxes map[uint]struct{}) error {
	var mailbox models.Mailbox
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		Joins("JOIN users ON users.id = mailboxes.owner").
		Where("users.name = ? AND mailboxes.name = ?", name, preferredMailbox).
		First(&mailbox).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// Fall back to the user's first mailbox when the preferred mailbox is absent.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Joins("JOIN users ON users.id = mailboxes.owner").
			Where("users.name = ?", name).
			Order("mailboxes.id").
			First(&mailbox).Error; err != nil {
			return err
		}
	}

	if _, ok := seenMailboxes[mailbox.ID]; ok {
		return nil
	}

	assignedUID := mailbox.UIDNext
	mailbox.UIDNext++
	if err := tx.Save(&mailbox).Error; err != nil {
		return err
	}

	if err := tx.Create(&models.MailToMailbox{
		MailID:    mailID,
		MailboxID: mailbox.ID,
		UID:       assignedUID,
		Flags:     flags,
	}).Error; err != nil {
		return err
	}
	seenMailboxes[mailbox.ID] = struct{}{}

	return nil
}

// @Summary Store a mail in the database by adresses
// @Tags Mail
// @Param Mail body MailRequestByAdress true "Mail to store"
// @Success 201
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
	var storedIDs []uint
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		stored := models.Mail{
			From:        request.From,
			To:          request.To,
			Raw:         request.Raw,
			ScheduledAt: truncateTime(request.ScheduledAt),
		}
		if err := tx.Create(&stored).Error; err != nil {
			return err
		}

		seenMailboxes := make(map[uint]struct{}, len(request.To)+1)
		seen := make(map[string]struct{}, len(request.To))

		// Associate the mail with each recipient's inbox.
		for _, name := range request.To {
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			if err := attachMailToMailbox(tx, name, "INBOX", stored.ID, request.Flags, seenMailboxes); err != nil {
				return err
			}
		}

		// Associate the mail with the sender's sent mailbox.
		if err := attachMailToMailbox(tx, request.From, "Sent", stored.ID, request.Flags, seenMailboxes); err != nil {
			return err
		}

		storedIDs = append(storedIDs, stored.ID)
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
	c.JSON(http.StatusCreated, gin.H{"ids": storedIDs})
}

type MailResponse struct {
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
// @Success 200 {array} MailResponse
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

	var mails []MailResponse
	if err := h.DB.Model(&models.Mail{}).
		Select("mails.*, mail_to_mailboxes.uid, mail_to_mailboxes.flags").
		Joins("JOIN mail_to_mailboxes ON mail_to_mailboxes.mail_id = mails.id").
		Where("mail_to_mailboxes.mailbox_id = ? AND mails.scheduled_at IS NULL", mailboxID).
		Order("mails.id ASC").
		Offset(offset).
		Limit(limit).
		Find(&mails).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []MailResponse
	for _, mail := range mails {
		response = append(response, MailResponse{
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

type FlagsRequest struct {
	MailID    uint     `json:"mail_id"`
	MailboxID uint     `json:"mailbox_id"`
	Flags     []string `gorm:"serializer:json" json:"flags"`
}

// @Summary Set Flags for specific mail to mailbox relation
// @Tags Mail
// @Param Mail body FlagsRequest true "List of flags to set and ids of mail and mailbox"
// @Success 202
// @Failure 400 "Invalid body"
// @Failure 404 "Couldnt find mail or mailbox id, as described in response"
// @Failure 500 "Internal server error"
// @Router /mail/set-flags [patch]
func (h *Handlers) SetFlags(c *gin.Context) {
	var req FlagsRequest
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

// @Summary Returns all Mails with Scheduled send time
// @Tags Mail
// @Param limit path int true "Limit request size"
// @Success 200 {array} MailResponse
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

	var response []MailResponse
	for _, mail := range mails {
		response = append(response, MailResponse{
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
// @Success 202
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
