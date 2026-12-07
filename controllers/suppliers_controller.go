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

func CreateSupplier(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":   http.StatusUnauthorized,
			"message":  "User not found",
			"supplier": nil,
		})
		return
	}

	var input dto.CreateSupplierInput
	if err := content.ShouldBind(&input); err != nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":   http.StatusBadRequest,
			"message":  utils.ErrorMessage(err),
			"supplier": nil,
		})
		return
	}

	// check Supplier name
	var SupplierName models.Suppliers
	cleanPicName := strings.TrimSpace(input.SupplierName)
	errSupplierName := config.DB.Where("LOWER(supplier_name) = LOWER(?)", cleanPicName).First(&SupplierName).Error

	if errSupplierName == nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":   http.StatusBadRequest,
			"message":  "Supplier name already existing",
			"supplier": nil,
		})
		return
	}

	// generate Supplier code
	// SupplierCode := utils.GenerateCode(input.SupplierName)

	// save to db
	Supplier := models.Suppliers{
		// SupplierCode: SupplierCode,
		SupplierName: content.PostForm("supplier_name"),
		Address:      input.Address,
		City:         input.City,
		PicName:      input.PicName,
		PhoneNumber:  input.PhoneNumber,
		IsActive:     input.IsActive,
	}

	config.DB.Create(&Supplier)

	content.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "Supplier created successfully",
		"supplier": gin.H{
			"id": Supplier.ID,
			// "Supplier_code": Supplier.SupplierCode,
			"Supplier_name": Supplier.SupplierName,
			"address":       Supplier.Address,
			"city":          Supplier.City,
			"pic_name":      Supplier.PicName,
			"phone_number":  Supplier.PhoneNumber,
			"is_active":     Supplier.IsActive,
			"created_at":    Supplier.CreatedAt,
		},
	})
}

func GetSuppliers(content *gin.Context) {
	query := config.DB.Model(&models.Suppliers{})

	// filter by query search
	search := content.Query("search")

	if search != "" {
		query = query.Where("supplier_name ILIKE ?", "%"+search+"%")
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

	suppliers := make([]dto.SupplierResponse, 0)

	err := query.
		Select("id", "supplier_name", "supplier_code", "address", "city", "pic_name", "phone_number", "is_active", "created_at").Where("is_active = 1").
		Limit(limit).
		Offset(offset).
		Order("supplier_name DESC").
		Find(&suppliers).Error

	if err != nil {
		content.JSON(http.StatusInternalServerError, gin.H{
			"status":    http.StatusInternalServerError,
			"message":   "Failed load data",
			"suppliers": nil,
			"meta":      nil,
		})
		return
	}

	content.JSON(http.StatusOK, gin.H{
		"status":    http.StatusOK,
		"message":   "Suppliers fetched successfully",
		"suppliers": suppliers,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"totalRows":  totalRows,
			"totalPages": totalPages,
		},
	})
}

func GetSupplierById(context *gin.Context) {
	paramsId := context.Param("id")

	supplier := make([]dto.SupplierResponse, 0)

	var getSupplier = config.DB.Model(&models.Suppliers{}).Select("id", "supplier_name", "supplier_code", "address", "city", "pic_name", "phone_number", "is_active", "created_at").Where("id =? AND is_active = 1", paramsId).First(&supplier).Error

	if getSupplier != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":   http.StatusNotFound,
			"message":  "Supplier not found",
			"supplier": nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":   http.StatusOK,
		"message":  "Supplier detail fetched successfully",
		"supplier": supplier,
	})
}

func UpdateSupplier(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":   http.StatusUnauthorized,
			"message":  "User not found",
			"supplier": nil,
		})
		return
	}

	paramsId := content.Param("id")
	var supplier dto.SupplierResponse

	// SELECT * FROM Suppliers WHERE id = '9' AND deleted_at IS NULL ORDER BY id LIMIT 1
	var getSupplier = config.DB.Model(&models.Suppliers{}).Select("id", "supplier_name", "Supplier_code", "address", "city", "pic_name", "phone_number", "is_active", "created_at").First(&supplier, paramsId).Error

	if getSupplier != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":   http.StatusNotFound,
			"message":  "Supplier not found",
			"supplier": nil,
		})
		return
	}

	if supplier_name := content.PostForm("supplier_name"); supplier_name != "" {
		supplier.SupplierName = supplier_name
	}

	if address := content.PostForm("address"); address != "" {
		supplier.Address = address
	}

	if city := content.PostForm("city"); city != "" {
		supplier.City = city
	}

	if pic_name := content.PostForm("pic_name"); pic_name != "" {
		supplier.PicName = pic_name
	}

	if phone_number := content.PostForm("phone_number"); phone_number != "" {
		supplier.PhoneNumber = phone_number
	}

	if IsActive := content.PostForm("is_active"); IsActive != "" {
		supplier.IsActive = IsActive
	}

	config.DB.Save(&supplier)
	content.JSON(http.StatusOK, gin.H{
		"status":   http.StatusOK,
		"message":  "Supplier updated successfully",
		"supplier": supplier,
	})
}

func DeleteSupplier(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
		})
		return
	}

	var supplier models.Suppliers
	paramsId := content.Param("id")

	var getSupplier = config.DB.First(&supplier, paramsId).Error

	if getSupplier != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Supplier not found",
		})
		return
	}

	config.DB.Delete(&supplier)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Supplier deleted successfully",
	})
}
