package dto

type CreateIcUnitInput struct {
	CCode    string `form:"cCode" binding:"required"`
	CDesc    string `form:"cDesc" binding:"required"`
	IsActive int    `form:"isActive" binding:"required,gt=0"`
}

type IcUnitResponse struct {
	ID        int    `json:"id"`
	CCode     string `json:"c_code"`
	CDesc     string `json:"c_desc"`
	IsActive  string `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

func (IcUnitResponse) TableName() string {
	return "ic_units"
}
