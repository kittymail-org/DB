package handlers

import (
	"fmt"

	"kittymail-database/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MailRequest struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

// @Summary Store a mail in the database
// @Tags Mail
// @Param Mail body MailRequest true "Mail to store"
// @Success 200
// @Failure 400 "Invalid request body"
// @Failure 500 "Could not store mail"
// @Router /mail/create [post]
func (h *Handlers) StoreMail(c *gin.Context) {
	var mail MailRequest
	fmt.Println(mail.Title + mail.From + mail.To)
	if err := c.BindJSON(&mail); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	var mailStore = models.Mail{
		From:  mail.From,
		To:    mail.To,
		Title: mail.Title,
		Body:  mail.Body,
	}

	if err := h.DB.Create(&mailStore).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Mail stored successfully", "id": mailStore.ID})
}

// @Summary Get a user's mail list
// @Tags Mail
// @Param userID path string true "Recipient user ID"
// @Param offset path int true "Number of mails to skip"
// @Param limit path int true "Maximum number of mails to return"
// @Success 200
// @Failure 400 "Offset or limit is not a number"
// @Router /mail/list/:userID/:offset/:limit [GET]
func (h *Handlers) GetMails(c *gin.Context) {
	userId := c.Param("userID")
	offset := c.Param("offset")
	limit := c.Param("limit")

	offsetNum, err := strconv.Atoi(offset)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Offset is not a number"})
		return
	}
	limitNum, err := strconv.Atoi(limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Limit is not a number"})
		return
	}

	var mails []models.Mail
	h.DB.Select("id", "from", "title", "created_at").Find(&mails).Where("to = ?", userId).Offset(offsetNum).Limit(limitNum)

	c.JSON(http.StatusOK, gin.H{"message": "ok", "data": mails})
}

// @Summary Gets all informations about specific email
// @Tags Mail
// @Param mailID path string true "Mail ID"
// @Success 200
// @Failure 404 "ID Not Found"
// @Failure 500 "Internal Server Error"
// @Router /mail/info/:mailID [GET]
func (h *Handlers) GetMailInfo(c *gin.Context) {
	mailId := c.Param("mailID")

	var mail models.Mail
	if err := h.DB.Where("id = ?", mailId).First(&mail).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": mailId + " Not Found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "ok", "data": mail})
}

type DeleteMailRequest struct {
	ID uint `json:"id"`
}

// @Summary Remove Mail from database
// @Tags Mail
// @Param mailID path uint true "Mail ID"
// @Success 200
// @Failure 500 "Internal server error"
// @Router /mail/delete/{mailID} [delete]
func (h *Handlers) DeleteMail(c *gin.Context) {
	mailID := c.Param("mailID")

	if result := h.DB.Where("id = ?", mailID).Delete(&models.Mail{}); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Mail deleted Successfully"})
}
