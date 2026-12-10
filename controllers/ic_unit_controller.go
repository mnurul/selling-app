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

func CreateIcUnit(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"icUnit":  nil,
		})
		return
	}

	var input dto.CreateIcUnitInput
	if err := content.ShouldBind(&input); err != nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": utils.ErrorMessage(err),
			"icUnit":  nil,
		})
		return
	}

	// check Unit name
	var UnitName models.IcUnit
	cleanName := strings.TrimSpace(input.CDesc)
	errUnitName := config.DB.Where("LOWER(c_desc) = LOWER(?)", cleanName).First(&UnitName).Error

	if errUnitName == nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "icUnit name already existing",
			"icUnit":  nil,
		})
		return
	}

	// save to db
	Unit := models.IcUnit{
		CCode:    content.PostForm("cCode"),
		CDesc:    content.PostForm("cDesc"),
		IsActive: input.IsActive,
	}

	config.DB.Create(&Unit)

	content.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "icUnit created successfully",
		"icUnit": gin.H{
			"id":         Unit.ID,
			"cCode":      Unit.CCode,
			"cDesc":      Unit.CDesc,
			"isActive":   Unit.IsActive,
			"created_at": Unit.CreatedAt,
		},
	})
}

func GetIcUnits(content *gin.Context) {
	query := config.DB.Model(&models.IcUnit{})

	// filter by query search
	search := content.Query("search")

	if search != "" {
		query = query.Where("c_desc ILIKE ?", "%"+search+"%")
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

	Units := make([]dto.IcUnitResponse, 0)

	err := query.
		Select("id", "c_code", "c_desc", "is_active", "created_at").
		Where("is_active = 1").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&Units).Error

	if err != nil {
		content.JSON(http.StatusInternalServerError, gin.H{
			"status":  http.StatusInternalServerError,
			"message": "Failed load data",
			"icUnit":  nil,
			"meta":    nil,
		})
		return
	}

	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "icUnits fetched successfully",
		"icUnit":  Units,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"totalRows":  totalRows,
			"totalPages": totalPages,
		},
	})
}

func GetIcUnitById(context *gin.Context) {
	paramsId := context.Param("id")

	Unit := make([]dto.IcUnitResponse, 0)

	var getUnit = config.DB.Model(&models.IcUnit{}).Select("id", "c_code", "c_desc", "is_active", "created_at").
		Where("id =? AND is_active = 1", paramsId).First(&Unit).Error

	if getUnit != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "icUnit not found",
			"icUnit":  nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "icUnit detail fetched successfully",
		"icUnit":  Unit,
	})
}

func UpdateIcUnit(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"icUnit":  nil,
		})
		return
	}

	paramsId := content.Param("id")
	var Unit dto.IcUnitResponse

	// SELECT * FROM Units WHERE id = '9' AND deleted_at IS NULL ORDER BY id LIMIT 1
	var getUnit = config.DB.Model(&models.IcUnit{}).Select("id", "c_code", "c_desc", "is_active", "created_at").
		First(&Unit, paramsId).Error

	if getUnit != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "icUnit not found",
			"icUnit":  nil,
		})
		return
	}

	if cCode := content.PostForm("cCode"); cCode != "" {
		Unit.CCode = cCode
	}

	if cDesc := content.PostForm("cDesc"); cDesc != "" {
		Unit.CDesc = cDesc
	}

	if isActive := content.PostForm("isActive"); isActive != "" {
		Unit.IsActive = isActive
	}

	config.DB.Save(&Unit)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "icUnit updated successfully",
		"icUnit":  Unit,
	})
}

func DeleteIcUnit(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
		})
		return
	}

	var Unit models.IcUnit
	paramsId := content.Param("id")

	var getUnit = config.DB.First(&Unit, paramsId).Error

	if getUnit != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "icUnit not found",
		})
		return
	}

	config.DB.Delete(&Unit)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "icUnit deleted successfully",
	})
}
