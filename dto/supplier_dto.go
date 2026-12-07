package dto

type CreateSupplierInput struct {
	SupplierName string `form:"supplier_name" binding:"required"`
	Address      string `form:"address" binding:"required"`
	City         string `form:"city" binding:"required"`
	PicName      string `form:"pic_name" binding:"required"`
	PhoneNumber  string `form:"phone_number" binding:"required"`
	IsActive     int    `form:"is_active" binding:"required,gt=0"`
}

type SupplierResponse struct {
	ID           int    `json:"id"`
	SupplierCode string `json:"supplier_code"`
	SupplierName string `json:"supplier_name"`
	Address      string `json:"address"`
	City         string `json:"city"`
	PicName      string `json:"pic_name"`
	PhoneNumber  string `json:"phone_number"`
	IsActive     string `json:"is_active"`
	CreatedAt    string `json:"created_at"`
}

func (SupplierResponse) TableName() string {
	return "suppliers"
}
