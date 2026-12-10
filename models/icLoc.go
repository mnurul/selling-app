package models

import "gorm.io/gorm"

type IcLoc struct {
	gorm.Model
	CCode    string `json:"c_code"`
	CDesc    string `json:"c_desc"`
	CAdr     string `json:"c_adr"`
	CCity    string `json:"c_city"`
	CPic     string `json:"c_pic"`
	CPNumber string `json:"cp_number"`
	IsActive int    `json:"is_active"`
}
