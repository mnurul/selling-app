package models

import "gorm.io/gorm"

type IcItem struct {
	gorm.Model
	CCode       string `json:"cCode"`
	CDesc       string `json:"cDesc"`
	IdGrp       int    `json:"idGrp"`
	IcGrp       IcGrp  `gorm:"foreignKey:IdGrp" json:"icGrp"`
	IntMinStock int    `json:"intMinStock"`
	IntMaxStock int    `json:"intMaxStock"`
	IntPoPrice  int    `json:"intPoPrice"`
	IntSoPrice  int    `json:"intSoPrice"`
	IsActive    int    `json:"isActive"`
}
