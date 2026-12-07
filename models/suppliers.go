package models

import "gorm.io/gorm"

type Suppliers struct {
	gorm.Model
	SupplierCode string `json:"supplier_code"`
	SupplierName string `json:"supplier_name"`
	Address      string `json:"address"`
	City         string `json:"city"`
	PicName      string `json:"pic_name"`
	PhoneNumber  string `json:"phone_number"`
	IsActive     int    `json:"is_active"`
}
