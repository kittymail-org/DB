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
	{
		user := router.Group("/user")
		user.POST("/register", h.RegisterUser)
		user.DELETE("/delete/:userID", h.DeleteUser)
		user.GET("/get", h.GetUser)
		user.GET("/exists/:name", h.ExistsUser)
	}
	{
		mail := router.Group("/mail")
		mail.POST("/create", h.StoreMail)
		mail.POST("/create-by-adress", h.StoreMailByAdress)
		mail.DELETE("/delete/:mailID", h.DeleteMail)
		mail.GET("/list/:mailboxID/:offset/:limit", h.GetMails)
		mail.GET("/info/:mailID", h.GetMailInfo)
		mail.GET("/flags/:mail_id/:mailbox_id", h.GetFlags)
		mail.PATCH("/set-flags", h.SetFlags)
		mail.GET("/scheduled-mails/:limit", h.GetScheduledMails)
	}
	{
		mailbox := router.Group("/mailbox")
		mailbox.POST("/create", h.CreateMailbox)
		mailbox.GET("/list/:UserID", h.GetMailboxes)
		mailbox.GET("/info/:id", h.MailboxInfo)
		mailbox.PATCH("/set-name", h.SetName)
		mailbox.POST("/copy-mail", h.CopyMailToAnotherMailbox)
		mailbox.GET("/flags/:mailbox_id", h.GetMailboxFlags)
		mailbox.PATCH("/set-flags", h.SetMailboxFlags)
		mailbox.DELETE("/delete/:id", h.DeleteMailbox)
	}
}
