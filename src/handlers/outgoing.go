package handlers

import (
	"kittymail-database/models"

	"net/http"

	"github.com/gin-gonic/gin"
)

// @Summary Store drafts for email in work
// @Tags Drafts
// @Param Draft body models.Outgoing true "Draft to store"
// @Success 200
// @Failure 400 "Invalid Request Body"
// @Failure 500 "Internal Server Error"
// @Router /draft/create [POST]
func (h *Handlers) SaveDraft(c *gin.Context)  {
	var draft models.Outgoing
	if err := c.BindJSON(&draft); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
		return
	}

	if draft.IsSend == true {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Do not set IsSend param"})
		return
	}

	if err := h.DB.Create(&draft).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "draft saved"})
}