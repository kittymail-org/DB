package testutil

import (
	"errors"
	"kittymail-database/models"

	"gorm.io/gorm"
)

func CreateTestUser(db *gorm.DB) (models.User, error) {
	user := models.User{Name: "Test", Password: []byte("test")}

	if err := db.Create(&user).Error; err != nil {
		if err == gorm.ErrDuplicatedKey {
			return models.User{}, errors.New("Test user exists")
		}
		return models.User{}, err
	}

	return user, nil
}

func CreateTestMailbox(db *gorm.DB, owner uint, name string) (models.Mailbox, error) {
	mailbox := models.Mailbox{Owner: owner, Name: name}

	if err := db.Create(&mailbox).Error; err != nil {
		if err == gorm.ErrDuplicatedKey {
			return models.Mailbox{}, errors.New("Test mailbox exists")
		}
		return models.Mailbox{}, err
	}

	return mailbox, nil
}

func CreateTestMail(db *gorm.DB) (models.Mail, error) {
	mailbox := models.Mail{From: "test", To: []string{"test"}}

	if err := db.Create(&mailbox).Error; err != nil {
		if err == gorm.ErrDuplicatedKey {
			return models.Mail{}, errors.New("Test mail exists")
		}
		return models.Mail{}, err
	}

	return mailbox, nil
}

func JoinMailAndMailbox(db *gorm.DB, mailId uint, mailboxId uint) (models.MailToMailbox, error){
	var mailbox models.Mailbox
	if err := db.Where("id = ?", mailboxId).First(&mailbox).Error; err != nil{
		return models.MailToMailbox{}, err
	}

	uid := mailbox.UIDNext
	mailbox.UIDNext = mailbox.UIDNext + 1
	db.Save(&mailbox)

	relation := models.MailToMailbox{MailID: mailId, MailboxID: mailboxId, UID: uid}

	if err := db.Create(&relation).Error; err != nil {
		return models.MailToMailbox{}, err
	}

	return relation, nil
}