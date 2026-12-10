package models

import "gorm.io/gorm"

type IcGrp struct {
	gorm.Model
	CCode    string `json:"c_code"`
	CDesc    string `json:"c_desc"`
	IsActive int    `json:"is_active"`
}
