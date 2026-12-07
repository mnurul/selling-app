package models

import "gorm.io/gorm"

type Customers struct {
	gorm.Model
	CustomerCode string `json:"customer_code"`
	CustomerName string `json:"customer_name"`
	CustomerType string `json:"customer_type"`
	Address      string `json:"address"`
	City         string `json:"city"`
	Email        string `json:"email"`
	PhoneNumber  string `json:"phone_number"`
	IsActive     int    `json:"is_active"`
}
