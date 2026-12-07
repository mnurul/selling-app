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

func CreateWarehouse(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":    http.StatusUnauthorized,
			"message":   "User not found",
			"warehouse": nil,
		})
		return
	}

	var input dto.CreateWarehouseInput
	if err := content.ShouldBind(&input); err != nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":    http.StatusBadRequest,
			"message":   utils.ErrorMessage(err),
			"warehouse": nil,
		})
		return
	}

	// check Warehouse name
	var warehouseName models.Warehouses
	cleanName := strings.TrimSpace(input.WarehouseName)
	errWarehouseName := config.DB.Where("LOWER(warehouse_name) = LOWER(?)", cleanName).First(&warehouseName).Error

	if errWarehouseName == nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":    http.StatusBadRequest,
			"message":   "Warehouse name already existing",
			"warehouse": nil,
		})
		return
	}

	// generate Warehouse code
	// WarehouseCode := utils.GenerateCode(input.WarehouseName)

	// save to db
	warehouse := models.Warehouses{
		// WarehouseCode: WarehouseCode,
		WarehouseName: content.PostForm("warehouse_name"),
		Address:       input.Address,
		City:          input.City,
		PicName:       input.PicName,
		PhoneNumber:   input.PhoneNumber,
		IsActive:      input.IsActive,
	}

	config.DB.Create(&warehouse)

	content.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "Warehouse created successfully",
		"warehouse": gin.H{
			"id": warehouse.ID,
			// "Warehouse_code": Warehouse.WarehouseCode,
			"warehouse_name": warehouse.WarehouseName,
			"address":        warehouse.Address,
			"city":           warehouse.City,
			"pic_name":       warehouse.PicName,
			"phone_number":   warehouse.PhoneNumber,
			"is_active":      warehouse.IsActive,
			"created_at":     warehouse.CreatedAt,
		},
	})
}

func GetWarehouses(content *gin.Context) {
	query := config.DB.Model(&models.Warehouses{})

	// filter by query search
	search := content.Query("search")

	if search != "" {
		query = query.Where("warehouse_name ILIKE ?", "%"+search+"%")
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

	warehouses := make([]dto.WarehouseResponse, 0)

	err := query.
		Select("id", "warehouse_name", "warehouse_code", "address", "city", "pic_name", "phone_number", "is_active", "created_at").Where("is_active = 1").
		Limit(limit).
		Offset(offset).
		Order("warehouse_name DESC").
		Find(&warehouses).Error

	if err != nil {
		content.JSON(http.StatusInternalServerError, gin.H{
			"status":     http.StatusInternalServerError,
			"message":    "Failed load data",
			"warehouses": nil,
			"meta":       nil,
		})
		return
	}

	content.JSON(http.StatusOK, gin.H{
		"status":     http.StatusOK,
		"message":    "Warehouses fetched successfully",
		"warehouses": warehouses,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"totalRows":  totalRows,
			"totalPages": totalPages,
		},
	})
}

func GetWarehouseById(context *gin.Context) {
	paramsId := context.Param("id")

	warehouse := make([]dto.WarehouseResponse, 0)

	var getWarehouse = config.DB.Model(&models.Warehouses{}).Select("id", "warehouse_name", "warehouse_code", "address", "city", "pic_name", "phone_number", "is_active", "created_at").Where("id =? AND is_active = 1", paramsId).First(&warehouse).Error

	if getWarehouse != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":    http.StatusNotFound,
			"message":   "Warehouse not found",
			"warehouse": nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":    http.StatusOK,
		"message":   "Warehouse detail fetched successfully",
		"warehouse": warehouse,
	})
}

func UpdateWarehouse(content *gin.Context) {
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
	var warehouse dto.WarehouseResponse

	// SELECT * FROM Warehouses WHERE id = '9' AND deleted_at IS NULL ORDER BY id LIMIT 1
	var getWarehouse = config.DB.Model(&models.Warehouses{}).Select("id", "warehouse_name", "warehouse_code", "address", "city", "pic_name", "phone_number", "is_active", "created_at").First(&warehouse, paramsId).Error

	if getWarehouse != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":    http.StatusNotFound,
			"message":   "Warehouse not found",
			"warehouse": nil,
		})
		return
	}

	if warehouse_name := content.PostForm("warehouse_name"); warehouse_name != "" {
		warehouse.WarehouseName = warehouse_name
	}

	if address := content.PostForm("address"); address != "" {
		warehouse.Address = address
	}

	if city := content.PostForm("city"); city != "" {
		warehouse.City = city
	}

	if pic_name := content.PostForm("pic_name"); pic_name != "" {
		warehouse.PicName = pic_name
	}

	if phone_number := content.PostForm("phone_number"); phone_number != "" {
		warehouse.PhoneNumber = phone_number
	}

	if IsActive := content.PostForm("is_active"); IsActive != "" {
		warehouse.IsActive = IsActive
	}

	config.DB.Save(&warehouse)
	content.JSON(http.StatusOK, gin.H{
		"status":    http.StatusOK,
		"message":   "Warehouse updated successfully",
		"warehouse": warehouse,
	})
}

func DeleteWarehouse(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
		})
		return
	}

	var warehouse models.Warehouses
	paramsId := content.Param("id")

	var getWarehouse = config.DB.First(&warehouse, paramsId).Error

	if getWarehouse != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "Warehouse not found",
		})
		return
	}

	config.DB.Delete(&warehouse)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Warehouse deleted successfully",
	})
}
