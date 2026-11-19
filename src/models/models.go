package models

import (
	"time"

	"gorm.io/gorm"
)

type Mail struct {
	gorm.Model
	From        string   `gorm:"not null"`
	To          []string `gorm:"not null;serializer:json"`
	Raw         []byte
	ScheduledAt *time.Time
	Flags       []string `gorm:"serializer:json"`
}

type MailToMailbox struct {
	MailID    uint    `gorm:"primaryKey"`
	Mail      Mail    `gorm:"foreignKey:MailID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	MailboxID uint    `gorm:"primaryKey"`
	Mailbox   Mailbox `gorm:"foreignKey:MailboxID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	UID       uint32
}

type Mailbox struct {
	gorm.Model
	Owner       uint   `gorm:"foreignKey:UserID"`
	Name        string `gorm:"not null"`
	UIDNext     uint32
	UIDValidity uint32
}

type User struct {
	gorm.Model
	Name     string `gorm:"unique"`
	Password []byte `gorm:"not null"`
}
