package models

import "gorm.io/gorm"

type Products struct {
	gorm.Model
	ProductCode string `json:"product_code"`
	ProductName string `json:"product_name"`
	Stock       int    `json:"stock"`
	Price       int    `json:"price"`
	IsActive    int    `json:"is_active"`
	UserId      int    `json:"user_id"`
	User        Users  `gorm:"foreignKey:UserId" json:"user"`
}
