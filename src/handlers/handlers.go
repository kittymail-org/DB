package handlers

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	_ "kittymail-database/docs"
)

type Handlers struct {
	DB *gorm.DB
}

func NewHandlers(db *gorm.DB) *Handlers {
	return &Handlers{DB: db}
}

func (h *Handlers) Load(router *gin.Engine) {
	// {
	// 	user := router.Group("/user")
	// 	user.POST("/register", h.RegisterUser)
	// 	user.DELETE("/delete/:userID", h.DeleteUser)
	// 	user.POST("/exists", h.IfExistsEmails)
	// 	user.GET("/get", h.GetUser)
	// }
	{
		mail := router.Group("/mail")
		mail.POST("/create", h.StoreMail)
		mail.POST("/create-by-address", h.StoreMailByAddress)
		mail.DELETE("/delete/:mailID", h.DeleteMail)
		mail.GET("/list/:mailboxID/:offset/:limit", h.GetMails)
		mail.GET("/info/:mailID", h.GetMailInfo)
	}
	{
		mailbox := router.Group("/mailbox")
		mailbox.POST("/list", h.GetMailboxes)
		mailbox.GET("/info/:id", h.MailboxInfo)
	}
}
