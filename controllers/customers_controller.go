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
)

func CreateCustomer(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":   http.StatusUnauthorized,
			"message":  "User not found",
			"customer": nil,
		})
		return
	}

	var input dto.CreateCustomerInput
	if err := content.ShouldBind(&input); err != nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":   http.StatusBadRequest,
			"message":  utils.ErrorMessage(err),
			"customer": nil,
		})
		return
	}

	// check customer name
	var customerEmail models.Customers
	cleanEmail := strings.TrimSpace(input.Email)
	errCustomerEmail := config.DB.Where("LOWER(email) = LOWER(?)", cleanEmail).First(&customerEmail).Error

	if errCustomerEmail == nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":   http.StatusBadRequest,
			"message":  "Customer email already existing",
			"customer": nil,
		})
		return
	}

	// generate customer code
	// CustomerCode := utils.GenerateCode(input.CustomerName)

	// save to db
	customer := models.Customers{
		// CustomerCode: CustomerCode,
		CustomerName: content.PostForm("customer_name"),
		CustomerType: content.PostForm("customer_type"),
		Address:      input.Address,
		City:         input.City,
		Email:        input.Email,
		PhoneNumber:  input.PhoneNumber,
		IsActive:     input.IsActive,
	}

	config.DB.Create(&customer)

	content.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "Customer created successfully",
		"customer": gin.H{
			"id": customer.ID,
			// "customer_code": customer.CustomerCode,
			"customer_name": customer.CustomerName,
			"customer_type": customer.CustomerType,
			"address":       customer.Address,
			"city":          customer.City,
			"email":         customer.Email,
			"phone_number":  customer.PhoneNumber,
			"is_active":     customer.IsActive,
			"created_at":    customer.CreatedAt,
		},
	})
}

func GetCustomers(content *gin.Context) {
	query := config.DB.Model(&models.Customers{})

	// filter by query search
	search := content.Query("search")

	if search != "" {
		query = query.Where("customer_name ILIKE ?", "%"+search+"%")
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

	customers := make([]dto.CustomerResponse, 0)

	err := query.
		Select("id", "customer_name", "customer_code", "customer_type", "address", "city", "email", "phone_number", "is_active", "created_at").Where("is_active = 1").
		Limit(limit).
		Offset(offset).
		Order("customer_name DESC").
		Find(&customers).Error

	if err != nil {
		content.JSON(http.StatusInternalServerError, gin.H{
			"status":    http.StatusInternalServerError,
			"message":   "Failed load data",
			"customers": nil,
			"meta":      nil,
		})
		return
	}

	content.JSON(http.StatusOK, gin.H{
		"status":    http.StatusOK,
		"message":   "Customers fetched successfully",
		"customers": customers,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"totalRows":  totalRows,
			"totalPages": totalPages,
		},
	})
}

func GetCustomerById(context *gin.Context) {
	paramsId := context.Param("id")

	customer := make([]dto.CustomerResponse, 0)

	var getcustomer = config.DB.Model(&models.Customers{}).Select("id", "customer_name", "customer_code", "customer_type", "address", "city", "email", "phone_number", "is_active", "created_at").Where("id =? AND is_active = 1", paramsId).First(&customer).Error

	if getcustomer != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":   http.StatusNotFound,
			"message":  "Customer not found",
			"customer": nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":   http.StatusOK,
		"message":  "Customer detail fetched successfully",
		"customer": customer,
	})
}

func UpdateCustomer(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"event":   nil,
		})
		return
	}

	paramsId := content.Param("id")
	var customer dto.CustomerResponse

	// SELECT * FROM customers WHERE id = '9' AND deleted_at IS NULL ORDER BY id LIMIT 1
	var getcustomer = config.DB.Model(&models.Customers{}).Select("id", "customer_name", "customer_code", "customer_type", "address", "city", "email", "phone_number", "is_active", "created_at").First(&customer, paramsId).Error

	if getcustomer != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":   http.StatusNotFound,
			"message":  "Customer not found",
			"customer": nil,
		})
		return
	}

	if customer_name := content.PostForm("customer_name"); customer_name != "" {
		customer.CustomerName = customer_name
	}

	if customer_type := content.PostForm("customer_type"); customer_type != "" {
		customer.CustomerType = customer_type
	}

	if address := content.PostForm("address"); address != "" {
		customer.Address = address
	}

	if city := content.PostForm("city"); city != "" {
		customer.City = city
	}

	if email := content.PostForm("email"); email != "" {
		customer.Email = email
	}

	if phone_number := content.PostForm("phone_number"); phone_number != "" {
		customer.PhoneNumber = phone_number
	}

	if IsActive := content.PostForm("is_active"); IsActive != "" {
		customer.IsActive = IsActive
	}

	config.DB.Save(&customer)
	content.JSON(http.StatusOK, gin.H{
		"status":   http.StatusOK,
		"message":  "Customer updated successfully",
		"customer": customer,
	})
}

func DeleteCustomer(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
		})
		return
	}

	var customer models.Customers
	paramsId := content.Param("id")

	var getcustomer = config.DB.First(&customer, paramsId).Error

	if getcustomer != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Customer not found",
		})
		return
	}

	config.DB.Delete(&customer)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Customer deleted successfully",
	})
}
