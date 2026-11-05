package handlers

import (
	"fmt"

	"kittymail-database/models"
	"net/http"

	"github.com/gin-gonic/gin"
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

type DeleteMailRequest struct {
	ID uint `json:"id"`
}

// @Summary Remove Mail from database
// @Tags Mail
// @Param mailID path uint true "Mail ID"
// @Success 200
// @Failure 500 "Internal server error"
func (h *Handlers) DeleteMail(c *gin.Context) {
	mailID := c.Param("mailID")

	if result := h.DB.Where("id = ?", mailID).Delete(&models.Mail{}); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Mail deleted Successfully"})
}