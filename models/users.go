package models

import (
	"gorm.io/gorm"
)

// one to many -> one user to create many events
// type for return data user
type Users struct {
	gorm.Model
	Name     string     `json:"name"`
	Email    string     `json:"email"`
	Password string     `json:"password"`
	IsActive int        `json:"is_active"`
	Products []Products `gorm:"foreignKey:UserId" json:"products"`
}
