package models

import (
	"gorm.io/gorm"
)

type Mail struct {
	gorm.Model
	From  string   `gorm:"not null"`
	To    []string `gorm:"not null;serializer:json"`
	UID   uint32
	Raw   []byte
	Flags []string `gorm:"serializer:json"`
}

type MailToMailbox struct {
	MailID    uint    `gorm:"primaryKey"`
	Mail      Mail    `gorm:"foreignKey:MailID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
	MailboxID uint    `gorm:"primaryKey"`
	Mailbox   Mailbox `gorm:"foreignKey:MailboxID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`
}

type Mailbox struct {
	gorm.Model
	Owner       uint   `gorm:"foreignKey:UserID"`
	Address     string `gorm:"not null"`
	UIDNext     uint32
	UIDValidity uint32
}

type User struct {
	gorm.Model
	Name     string
	Password []byte `gorm:"not null"`
}
