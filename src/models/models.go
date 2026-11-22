package models

import (
	"time"

	"gorm.io/gorm"
)

type Mail struct {
	gorm.Model
	From  string   `gorm:"not null"`
	To    []string `gorm:"not null;serializer:json"`
	Raw   []byte
	ScheduledAt *time.Time
}

type MailToMailbox struct {
	MailID    uint    `gorm:"foreignKey:MailID"`
	MailboxID uint    `gorm:"foreignKey:MailboxID"`
	UID       uint32
	Flags []string `gorm:"serializer:json"`
}

type Mailbox struct {
	gorm.Model
	Owner       uint   `gorm:"foreignKey:UserID"`
	Name        string `gorm:"not null"`
	UIDNext     uint32
	UIDValidity uint32
	Flags []string `gorm:"serializer:json"`
}

type User struct {
	gorm.Model
	Name     string `gorm:"unique"`
	Password []byte `gorm:"not null"`
}
