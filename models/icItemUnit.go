package models

import "gorm.io/gorm"

type IcItemUnit struct {
	gorm.Model
	IdItem   int     `json:"idItem"`
	IcItem   IcItem  `gorm:"foreignKey:IdItem" json:"icItem"`
	IdUnit   int     `json:"idUnit"`
	IcUnit   IcUnit  `gorm:"foreignKey:IdUnit" json:"icUnit"`
	NumConv  float64 `json:"numConv"`
	IsActive int     `json:"isActive"`
}
