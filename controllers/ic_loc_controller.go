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

func CreateIcLoc(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"icLoc":   nil,
		})
		return
	}

	var input dto.CreateIcLocInput
	if err := content.ShouldBind(&input); err != nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": utils.ErrorMessage(err),
			"icLoc":   nil,
		})
		return
	}

	// check IcLoc name
	var IcLocName models.IcLoc
	cleanName := strings.TrimSpace(input.CCode)
	errIcLocName := config.DB.Where("LOWER(c_code) = LOWER(?)", cleanName).First(&IcLocName).Error

	if errIcLocName == nil {
		content.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "IcLoc code already existing",
			"icLoc":   nil,
		})
		return
	}

	// save to db
	IcLoc := models.IcLoc{
		CCode:    content.PostForm("cCode"),
		CDesc:    content.PostForm("cDesc"),
		CAdr:     content.PostForm("cAdr"),
		CCity:    content.PostForm("cCity"),
		CPic:     content.PostForm("cPic"),
		IsActive: input.IsActive,
	}

	config.DB.Create(&IcLoc)

	content.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "IcLoc created successfully",
		"icLoc": gin.H{
			"id":         IcLoc.ID,
			"cCode":      IcLoc.CCode,
			"cDesc":      IcLoc.CDesc,
			"cAdr":       IcLoc.CAdr,
			"cCity":      IcLoc.CCity,
			"cPic":       IcLoc.CPic,
			"isActive":   IcLoc.IsActive,
			"created_at": IcLoc.CreatedAt,
		},
	})
}

func GetIcLocs(content *gin.Context) {
	query := config.DB.Model(&models.IcLoc{})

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

	IcLocs := make([]dto.IcLocResponse, 0)

	err := query.
		Select("id", "c_code", "c_desc", "c_adr", "c_city", "c_pic", "cp_number", "is_active", "created_at").Where("is_active = 1").
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&IcLocs).Error

	if err != nil {
		content.JSON(http.StatusInternalServerError, gin.H{
			"status":  http.StatusInternalServerError,
			"message": "Failed load data",
			"icLocs":  nil,
			"meta":    nil,
		})
		return
	}

	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "IcLocs fetched successfully",
		"icLocs":  IcLocs,
		"meta": gin.H{
			"page":       page,
			"limit":      limit,
			"totalRows":  totalRows,
			"totalPages": totalPages,
		},
	})
}

func GetIcLocById(context *gin.Context) {
	paramsId := context.Param("id")

	IcLoc := make([]dto.IcLocResponse, 0)

	var getIcLoc = config.DB.Model(&models.IcLoc{}).Select("id", "c_code", "c_desc", "c_adr", "c_city", "c_pic", "cp_number", "is_active", "created_at").Where("id =? AND is_active = 1", paramsId).First(&IcLoc).Error

	if getIcLoc != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "IcLoc not found",
			"icLoc":   nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "IcLoc detail fetched successfully",
		"icLoc":   IcLoc,
	})
}

func UpdateIcLoc(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"icLoc":   nil,
		})
		return
	}

	paramsId := content.Param("id")
	var IcLoc dto.IcLocResponse

	// SELECT * FROM IcLocs WHERE id = '9' AND deleted_at IS NULL ORDER BY id LIMIT 1
	var getIcLoc = config.DB.Model(&models.IcLoc{}).Select("id", "c_code", "c_desc", "c_adr", "c_city", "c_pic", "cp_number", "is_active", "created_at").First(&IcLoc, paramsId).Error

	if getIcLoc != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "IcLoc not found",
			"icLoc":   nil,
		})
		return
	}

	if cCode := content.PostForm("cCode"); cCode != "" {
		IcLoc.CCode = cCode
	}

	if cDesc := content.PostForm("cDesc"); cDesc != "" {
		IcLoc.CDesc = cDesc
	}

	if cAdr := content.PostForm("cAdr"); cAdr != "" {
		IcLoc.CAdr = cAdr
	}

	if cCity := content.PostForm("cCity"); cCity != "" {
		IcLoc.CCity = cCity
	}

	if cPic := content.PostForm("cPic"); cPic != "" {
		IcLoc.CPic = cPic
	}

	if IsActive := content.PostForm("is_active"); IsActive != "" {
		IcLoc.IsActive = IsActive
	}

	config.DB.Save(&IcLoc)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "IcLoc updated successfully",
		"icLoc":   IcLoc,
	})
}

func DeleteIcLoc(content *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	_, exists := content.Get("userID")
	if !exists {
		content.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
		})
		return
	}

	var IcLoc models.IcLoc
	paramsId := content.Param("id")

	var getIcLoc = config.DB.First(&IcLoc, paramsId).Error

	if getIcLoc != nil {
		content.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "IcLoc not found",
		})
		return
	}

	config.DB.Delete(&IcLoc)
	content.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "IcLoc deleted successfully",
	})
}
