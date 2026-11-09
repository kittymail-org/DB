package handlers

import (
	"errors"
	"kittymail-database/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MailRequest struct {
	From      string   `json:"from" binding:"required"`
	To        []string `json:"to" binding:"required"`
	Raw       []byte   `json:"raw"`
	Flags     []string `json:"flags"`
	MailboxID uint     `json:"mailboxId" binding:"required"`
}

// @Summary Store a mail in the database by mailboxId
// @Tags Mail
// @Param Mail body MailRequest true "Mail to store"
// @Success 200
// @Failure 400 "Invalid request body"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Could not store mail"
// @Router /mail/create [post]
func (h *Handlers) StoreMail(c *gin.Context) {
	var mail MailRequest
	if err := c.ShouldBindJSON(&mail); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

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
			From:  mail.From,
			To:    mail.To,
			Raw:   mail.Raw,
			Flags: mail.Flags,
			UID:   mailbox.UIDNext,
		}
		if err := tx.Create(&stored).Error; err != nil {
			return err
		}
		return tx.Create(&models.MailToMailbox{
			MailID:    stored.ID,
			MailboxID: mailbox.ID,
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
	c.JSON(http.StatusOK, gin.H{"message": "Mail stored successfully", "id": stored.ID})
}

type MailRequestByAddress struct {
	From  string   `json:"from" binding:"required"`
	To    []string `json:"to" binding:"required"`
	Raw   []byte   `json:"raw"`
	Flags []string `json:"flags"`
}

// @Summary Store a mail in the database by addresses
// @Tags Mail
// @Param Mail body MailRequestByAddress true "Mail to store"
// @Success 200
// @Failure 400 "Invalid request body"
// @Failure 404 "Mailbox not found"
// @Failure 500 "Could not store mail"
// @Router /mail/create-by-address [post]
func (h *Handlers) StoreMailByAddress(c *gin.Context) {
	var request MailRequestByAddress
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}
	if len(request.To) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "At least one recipient is required"})
		return
	}

	var storedIDs []uint
	err := h.DB.Transaction(func(tx *gorm.DB) error {
		seen := make(map[string]struct{}, len(request.To))
		for _, address := range request.To {
			if _, ok := seen[address]; ok {
				continue
			}
			seen[address] = struct{}{}

			var mailbox models.Mailbox
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("address = ?", address).First(&mailbox).Error; err != nil {
				return err
			}
			mailbox.UIDNext++
			if err := tx.Save(&mailbox).Error; err != nil {
				return err
			}

			stored := models.Mail{
				From:  request.From,
				To:    request.To,
				Raw:   request.Raw,
				Flags: request.Flags,
				UID:   mailbox.UIDNext,
			}
			if err := tx.Create(&stored).Error; err != nil {
				return err
			}
			if err := tx.Create(&models.MailToMailbox{MailID: stored.ID, MailboxID: mailbox.ID}).Error; err != nil {
				return err
			}
			storedIDs = append(storedIDs, stored.ID)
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
	c.JSON(http.StatusOK, gin.H{"message": "Mail stored successfully", "ids": storedIDs})
}

// @Summary Get mail in a mailbox
// @Tags Mail
// @Param mailboxID path uint true "Mailbox ID"
// @Param offset path int true "Number of mails to skip"
// @Param limit path int true "Maximum number of mails to return"
// @Success 200
// @Failure 400 "Mailbox ID, offset, or limit is invalid"
// @Router /mail/list/:mailboxID/:offset/:limit [GET]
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

	var mails []models.Mail
	if err := h.DB.Model(&models.Mail{}).
		Joins("JOIN mail_to_mailboxes ON mail_to_mailboxes.mail_id = mails.id").
		Where("mail_to_mailboxes.mailbox_id = ?", mailboxID).
		Order("mails.id ASC").
		Offset(offset).
		Limit(limit).
		Find(&mails).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "ok", "data": mails})
}

// @Summary Get information about a specific mail
// @Tags Mail
// @Param mailID path string true "Mail ID"
// @Success 200
// @Failure 404 "ID Not Found"
// @Failure 400 "Invalid mail ID"
// @Failure 500 "Internal Server Error"
// @Router /mail/info/:mailID [GET]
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
	c.JSON(http.StatusOK, gin.H{"message": "ok", "data": mail})
}

// @Summary Remove Mail from database
// @Tags Mail
// @Param mailID path uint true "Mail ID"
// @Success 200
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
	c.JSON(http.StatusOK, gin.H{"message": "Mail deleted Successfully"})
}
