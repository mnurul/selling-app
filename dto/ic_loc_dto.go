package dto

type CreateIcLocInput struct {
	CCode    string `form:"cCode" binding:"required"`
	CDesc    string `form:"cDesc" binding:"required"`
	CAdr     string `form:"cAdr" binding:"required"`
	CCity    string `form:"cCity" binding:"required"`
	CPic     string `form:"cPic" binding:"required"`
	IsActive int    `form:"isActive" binding:"required,gt=0"`
}

type IcLocResponse struct {
	ID        int    `json:"id"`
	CCode     string `json:"c_code"`
	CDesc     string `json:"c_desc"`
	CAdr      string `json:"c_adr"`
	CCity     string `json:"c_city"`
	CPic      string `json:"c_pic"`
	IsActive  string `json:"is_active"`
	CreatedAt string `json:"created_at"`
}

func (IcLocResponse) TableName() string {
	return "ic_locs"
}
