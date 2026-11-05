package handlers

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"kittymail-database/models"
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
// @Router /mail/store [post]
func (h *Handlers) StoreMail(c *gin.Context) {
	var mail MailRequest
	fmt.Println(mail.Title + mail.From + mail.To)
	if err := c.BindJSON(&mail); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}

	var mailStore = models.Mail{
		From:  mail.From,
		To:    mail.To,
		Title: mail.Title,
		Body:  mail.Body,
	}

	if err := h.DB.Create(&mailStore).Error; err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "Mail stored successfully"})
}