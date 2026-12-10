package controllers

import (
	"math"
	"net/http"
	"selling/config"
	"selling/dto"
	"selling/models"
	"selling/utils"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateProduct(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	// getUserId, exists := content.Get("userID")
	// if !exists {
	// 	content.JSON(http.StatusUnauthorized, gin.H{
	// 		"status":  http.StatusUnauthorized,
	// 		"message": "User not found",
	// 		"product": nil,
	// 	})
	// 	return
	// }

	var input dto.CreateProductInput
	if err := content.ShouldBind(&input); err != nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": utils.ErrorMessage(err),
			"product": nil,
		})
		return
	}

	// check product name
	var productName models.IcItem
	cleanName := strings.TrimSpace(input.ProductName)
	errProductName := config.DB.Where("LOWER(product_name) = LOWER(?)", cleanName).First(&productName).Error

	if errProductName == nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Product name already existing",
			"product": nil,
		})
		return
	}

	// generate product code
	// ProductCode := utils.GenerateCode(input.ProductName)

	// save to db
	product := models.IcItem{
		// ProductCode: ProductCode,
		// ProductName: content.PostForm("product_name"),
		// Stock:       input.Stock,
		// Price:       input.Price,
		IsActive: input.IsActive,
		// UserId:      getUserId.(int),
	}

	config.DB.Create(&product)

	// table User -> table Products
	// .Association -> only one relation
	user := make([]dto.UserResponse, 0)
	config.DB.Model(&product).Select("id", "name", "email").Association("User").Find(&user)

	content.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "Product created successfully",
		"product": gin.H{
			"id": product.ID,
			// "product_code": product.ProductCode,
			// "product_name": product.ProductName,
			// "stock":        product.Stock,
			// "price":        product.Price,
			"is_active":  product.IsActive,
			"created_at": product.CreatedAt,
			// "userId":       product.UserId,
			// "user":         user,
		},
	})
}

func GetProducts(content *gin.Context) {
	query := config.DB.Model(&models.IcItem{})

	// filter by query search
	search := content.Query("search")

	if search != "" {
		query = query.Where("product_name ILIKE ?", "%"+search+"%")
	}

	// count all data
	var totalRows int64
	query.Count(&totalRows)

	pageStr := content.DefaultQuery("page", "1")
	limitStr := content.DefaultQuery("limit", "5")

	// strconv.Atoi -> convert string to int
	page, errPage := strconv.Atoi(pageStr)
	if errPage != nil || page < 1 {
		page = 1
	}

	limit, errLimit := strconv.Atoi(limitStr)
	if errLimit != nil || limit < 1 {
		limit = 5
	}

	// count offset
	offset := (page - 1) * limit

	// count data page
	totalPages := int(math.Ceil(float64(totalRows) / float64(limit)))

	products := make([]dto.ProductResponse, 0)

	err := query.
		Select("id", "product_name", "product_code", "stock", "price", "is_active", "created_at", "user_id").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "email", "created_at")
		}).Where("is_active = 1").
		Limit(limit).
		Offset(offset).
		Order("product_name DESC").
		Find(&products).Error

	if err != nil {
		content.JSON(http.StatusInternalServerError, gin.H{
			"status":   http.StatusInternalServerError,
			"message":  "Failed load data",
			"products": nil,
			"meta":     nil,
		})
		return
	}

	content.JSON(http.StatusOK, gin.H{
		"status":   http.StatusOK,
		"message":  "Products fetched successfully",
		"products": products,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"totalRows":  totalRows,
			"totalPages": totalPages,
		},
	})
}

func GetProductById(context *gin.Context) {
	paramsId := context.Param("id")

	product := make([]dto.ProductResponse, 0)

	var getProduct = config.DB.Model(&models.IcItem{}).Select("id", "product_name", "product_code", "stock", "price", "is_active", "created_at", "user_id").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "email", "created_at")
		}).Where("id =? AND is_active = 1", paramsId).First(&product).Error

	if getProduct != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Product not found",
			"product": nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Product detail fetched successfully",
		"product": product,
	})
}

func UpdateProduct(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	userId, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"product": nil,
		})
		return
	}

	paramsId := content.Param("id")
	var product dto.ProductResponse

	// SELECT * FROM products WHERE id = '9' AND deleted_at IS NULL ORDER BY id LIMIT 1
	var getProduct = config.DB.Model(&models.IcItem{}).Select("id", "product_name", "product_code", "stock", "price", "is_active", "created_at", "user_id").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id", "name", "email", "created_at")
		}).First(&product, paramsId).Error

	if getProduct != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Product not found",
			"product": nil,
		})
		return
	}

	if product.UserId != userId {
		content.JSON(http.StatusForbidden, gin.H{
			"status":  http.StatusForbidden,
			"message": "Unauthorized for this product",
			"product": nil,
		})
		return
	}

	if product_name := content.PostForm("product_name"); product_name != "" {
		product.ProductName = product_name

		// generate product code
		product.ProductCode = utils.GenerateCode(product_name)
	}

	if stock := content.PostForm("stock"); stock != "" {
		product.Stock = stock
	}

	if price := content.PostForm("price"); price != "" {
		product.Price = price
	}

	if IsActive := content.PostForm("is_active"); IsActive != "" {
		product.IsActive = IsActive
	}

	config.DB.Save(&product)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Product updated successfully",
		"product": product,
	})
}

func DeleteProduct(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	// userId, exists := content.Get("userID")
	// if !exists {
	// 	content.JSON(http.StatusUnauthorized, gin.H{
	// 		"status":  http.StatusUnauthorized,
	// 		"message": "User not found",
	// 	})
	// 	return
	// }

	var product models.IcItem
	paramsId := content.Param("id")

	var getProduct = config.DB.First(&product, paramsId).Error

	if getProduct != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Product not found",
		})
		return
	}

	// if product.UserId != userId {
	// 	content.JSON(http.StatusForbidden, gin.H{
	// 		"status":  http.StatusForbidden,
	// 		"message": "Unauthorized for this product",
	// 	})
	// 	return
	// }

	config.DB.Delete(&product)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Product deleted successfully",
	})
}
