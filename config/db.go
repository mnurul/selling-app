package config

import (
	"fmt"
	"log"
	"os"

	"selling/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dbUri := os.Getenv("DATABASE_URI")

	if dbUri == "" {
		log.Fatal("DATABASE_URI is not set")
		return
	}

	database, err := gorm.Open(postgres.Open(dbUri), &gorm.Config{})

	if err != nil {
		log.Fatal("Failed to connect to database", err)
		return
	}

	// add new table to migration
	err = database.AutoMigrate(&models.IcItem{}, models.Suppliers{}, models.IcLoc{}, models.Customers{}, models.Users{}, models.IcGrp{}, models.IcUnit{}, models.IcItemUnit{})

	if err != nil {
		log.Fatal("Failed to migrate database", err)
		return
	}

	DB = database
	fmt.Println("Success connect DB")
}
