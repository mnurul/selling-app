package dto

type CreateProductInput struct {
	ProductName string `form:"product_name" binding:"required"`
	Stock       int    `form:"stock" binding:"required,gt=0"`
	Price       int    `form:"price" binding:"required,gt=0"`
	IsActive    int    `form:"is_active" binding:"required,gt=0"`
}

// type UpdateProductInput struct {
// 	Name        string `form:"name"`
// 	Description string `form:"description"`
// 	Price       int    `form:"price"`
// }

type ProductResponse struct {
	ID          int          `json:"id"`
	ProductCode string       `json:"product_code"`
	ProductName string       `json:"product_name"`
	Stock       string       `json:"stock"`
	Price       string       `json:"price"`
	IsActive    string       `json:"is_active"`
	CreatedAt   string       `json:"created_at"`
	UserId      int          `json:"user_id"`
	User        UserResponse `gorm:"foreignKey:UserId" json:"user"`
}

func (ProductResponse) TableName() string {
	return "products"
}
