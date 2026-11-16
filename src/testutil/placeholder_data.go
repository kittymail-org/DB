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

