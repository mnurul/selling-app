package models

import "gorm.io/gorm"

type Warehouses struct {
	gorm.Model
	WarehouseCode string `json:"warehouse_code"`
	WarehouseName string `json:"warehouse_name"`
	Address       string `json:"address"`
	City          string `json:"city"`
	PicName       string `json:"pic_name"`
	PhoneNumber   string `json:"phone_number"`
	IsActive      int    `json:"is_active"`
}
