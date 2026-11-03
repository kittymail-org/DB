package models

import (
	"gorm.io/gorm"
)

type Draft struct {
	gorm.Model
	From  string `gorm:"not null;foreignKey:UserID"`
	To    string
	Title string
	Body  string
}

type Mail struct {
	gorm.Model
	To    string `gorm:"not null;foreignKey:UserID"`
	From  string
	Title string
	Body  string
}

type User struct {
	gorm.Model
	Email    string `gorm:"unique"`
	Password []byte `gorm:"not null"`
}