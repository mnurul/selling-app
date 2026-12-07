package controllers

import (
	"net/http"
	"os"
	"selling/dto"
	"selling/models"
	"time"

	"selling/config"
	"selling/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func RegisterUser(context *gin.Context) {
	var input dto.AuthInputRegister

	err := context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			// "error": err.Error(),
			"status":  http.StatusBadRequest,
			"message": utils.ErrorMessage(err),
			"user":    nil,
		})
		return
	}

	// check email
	var emailUser models.Users
	errEmail := config.DB.Where("email = ?", input.Email).First(&emailUser).Error
	// found same email is success and error nil
	// not found same email is failed and error not nil

	if errEmail == nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Email already existing",
			"user":    nil,
		})
		return
	}

	// hash password
	hashedPassword, errHash := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)

	if errHash != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Failed to hash password",
			"user":    nil,
		})
		return
	}

	// save to db
	user := models.Users{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	userCreated := config.DB.Create(&user).Error

	if userCreated != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": "Failed to create user",
			"user":    nil,
		})
		return
	}

	context.JSON(http.StatusCreated, gin.H{
		"status":  http.StatusCreated,
		"message": "User created successfully",
		"user": gin.H{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

func LoginUser(context *gin.Context) {
	var input dto.AuthInputLogin

	err := context.ShouldBindJSON(&input)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"status":  http.StatusBadRequest,
			"message": utils.ErrorMessage(err),
			"token":   nil,
			"user":    nil,
		})
		return
	}

	// check user
	var user models.Users
	userData := config.DB.Where("email = ?", input.Email).First(&user).Error

	if userData != nil {
		context.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"token":   nil,
			"user":    nil,
		})
		return
	}

	// table User -> table Products
	// .Association -> only one relation
	products := make([]dto.ProductResponse, 0)
	config.DB.Model(&user).Select("id", "product_name", "product_code", "stock", "price", "is_active", "created_at", "user_id").Association("Products").Find(&products)

	// check password
	errHashPassword := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))

	if errHashPassword != nil {
		context.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "Invalid password",
			"token":   nil,
			"user":    nil,
		})
		return
	}

	// create token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": user.ID,
		"exp": time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"status":  http.StatusInternalServerError,
			"message": "Failed to create token",
			"token":   nil,
			"user":    nil,
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "User logged in successfully",
		"token":   tokenString,
		"user": gin.H{
			"id":       user.ID,
			"name":     user.Name,
			"email":    user.Email,
			"products": products,
		},
	})
}

func GetCurrentUser(context *gin.Context) {
	// get userid from RequiredAuth auth_middleware
	userId, exists := context.Get("userID")
	// userId is data from middleware
	// exists return bool
	// if middleware success, exists return true
	// if middleware failed, exists return false

	if !exists {
		context.JSON(http.StatusUnauthorized, gin.H{
			"status":  http.StatusUnauthorized,
			"message": "User not found",
			"user":    nil,
		})
		return
	}

	var user models.Users
	userData := config.DB.Select("id", "name", "email").First(&user, userId).Error

	// get error when find user
	if userData != nil {
		context.JSON(http.StatusNotFound, gin.H{
			"status":  http.StatusNotFound,
			"message": "User not found",
			"user":    nil,
		})
		return
	}

	// table User -> table Products
	// .Association -> only one relation
	products := make([]dto.ProductResponse, 0)
	config.DB.Model(&user).Select("id", "product_name", "product_code", "stock", "price", "is_active", "created_at", "user_id").Association("Products").Find(&products)

	context.JSON(http.StatusOK, gin.H{
		"status":  http.StatusOK,
		"message": "Get user successfully",
		"user": gin.H{
			"id":       user.ID,
			"name":     user.Name,
			"email":    user.Email,
			"products": products,
		},
	})
}
