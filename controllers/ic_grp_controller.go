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

func CreateIcGrp(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"icGrp":   nil,
		})
		return
	}

	var input dto.CreateIcGrpInput
	if err := content.ShouldBind(&input); err != nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": utils.ErrorMessage(err),
			"icGrp":   nil,
		})
		return
	}

	// check Unit name
	var UnitName models.IcGrp
	cleanName := strings.TrimSpace(input.CDesc)
	errUnitName := config.DB.Where("LOWER(c_desc) = LOWER(?)", cleanName).First(&UnitName).Error

	if errUnitName == nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "IcGrp name already existing",
			"icGrp":   nil,
		})
		return
	}

	// save to db
	Unit := models.IcGrp{
		CCode:    content.PostForm("cCode"),
		CDesc:    content.PostForm("cDesc"),
		IsActive: input.IsActive,
	}

	config.DB.Create(&Unit)

	content.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "IcGrp created successfully",
		"icGrp": gin.H{
			"id":         Unit.ID,
			"cCode":      Unit.CCode,
			"cDesc":      Unit.CDesc,
			"isActive":   Unit.IsActive,
			"created_at": Unit.CreatedAt,
		},
	})
}

func GetIcGrps(content *gin.Context) {
	query := config.DB.Model(&models.IcGrp{})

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

	Units := make([]dto.IcGrpResponse, 0)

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
			"icGrp":   nil,
			"meta":    nil,
		})
		return
	}

	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "IcGrps fetched successfully",
		"icGrp":   Units,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"totalRows":  totalRows,
			"totalPages": totalPages,
		},
	})
}

func GetIcGrpById(context *gin.Context) {
	paramsId := context.Param("id")

	Unit := make([]dto.IcGrpResponse, 0)

	var getUnit = config.DB.Model(&models.IcGrp{}).Select("id", "c_code", "c_desc", "is_active", "created_at").
		Where("id =? AND is_active = 1", paramsId).First(&Unit).Error

	if getUnit != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "IcGrp not found",
			"icGrp":   nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "IcGrp detail fetched successfully",
		"icGrp":   Unit,
	})
}

func UpdateIcGrp(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"icGrp":   nil,
		})
		return
	}

	paramsId := content.Param("id")
	var Unit dto.IcGrpResponse

	// SELECT * FROM Units WHERE id = '9' AND deleted_at IS NULL ORDER BY id LIMIT 1
	var getUnit = config.DB.Model(&models.IcGrp{}).Select("id", "c_code", "c_desc", "is_active", "created_at").
		First(&Unit, paramsId).Error

	if getUnit != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "IcGrp not found",
			"icGrp":   nil,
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
		"message": "IcGrp updated successfully",
		"icGrp":   Unit,
	})
}

func DeleteIcGrp(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
		})
		return
	}

	var Unit models.IcGrp
	paramsId := content.Param("id")

	var getUnit = config.DB.First(&Unit, paramsId).Error

	if getUnit != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "IcGrp not found",
		})
		return
	}

	config.DB.Delete(&Unit)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "IcGrp deleted successfully",
	})
}
