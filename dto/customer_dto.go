package dto

type CreateCustomerInput struct {
	CustomerName string `form:"customer_name" binding:"required"`
	CustomerType string `form:"customer_type" binding:"required"`
	Address      string `form:"address" binding:"required"`
	City         string `form:"city" binding:"required"`
	Email        string `form:"email" binding:"required"`
	PhoneNumber  string `form:"phone_number" binding:"required"`
	IsActive     int    `form:"is_active" binding:"required,gt=0"`
}

type CustomerResponse struct {
	ID           int    `json:"id"`
	CustomerCode string `json:"customer_code"`
	CustomerName string `json:"customer_name"`
	CustomerType string `json:"customer_type"`
	Address      string `json:"address"`
	City         string `json:"city"`
	Email        string `json:"email"`
	PhoneNumber  string `json:"phone_number"`
	IsActive     string `json:"is_active"`
	CreatedAt    string `json:"created_at"`
}

func (CustomerResponse) TableName() string {
	return "customers"
}
