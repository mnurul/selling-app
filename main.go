package main

import (
	"log"

	"selling/config"
	controller "selling/controllers"
	middleware "selling/middlewares"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	// connect db
	config.ConnectDB()

	server := gin.Default()
	server.Use(cors.Default()) // All origins allowed by default

	// route
	api := server.Group("/api")
	{
		api.GET("/icunits", controller.GetIcUnits)
		api.GET("/icunit/:id", controller.GetIcUnitById)

		api.GET("/icgrps", controller.GetIcGrps)
		api.GET("/icgrp/:id", controller.GetIcGrpById)

		api.GET("/iclocs", controller.GetIcLocs)
		api.GET("/icloc/:id", controller.GetIcLocById)

		api.GET("/products", controller.GetProducts)
		api.GET("/product/:id", controller.GetProductById)

		api.GET("/customers", controller.GetCustomers)
		api.GET("/customer/:id", controller.GetCustomerById)

		api.GET("/suppliers", controller.GetSuppliers)
		api.GET("/supplier/:id", controller.GetSupplierById)

		api.POST("/auth/register", controller.RegisterUser)
		api.POST("/auth/login", controller.LoginUser)
	}

	// middleware
	protected := api.Group("/")
	protected.Use(middleware.RequiredAuth())
	{
		protected.POST("/icunit", controller.CreateIcUnit)
		protected.PUT("/icunit/:id", controller.UpdateIcUnit)
		protected.DELETE("/icunit/:id", controller.DeleteIcUnit)

		protected.POST("/icgrp", controller.CreateIcGrp)
		protected.PUT("/icgrp/:id", controller.UpdateIcGrp)
		protected.DELETE("/icgrp/:id", controller.DeleteIcGrp)

		protected.POST("/icloc", controller.CreateIcLoc)
		protected.PUT("/icloc/:id", controller.UpdateIcLoc)
		protected.DELETE("/icloc/:id", controller.DeleteIcLoc)

		protected.POST("/product", controller.CreateProduct)
		protected.PUT("/product/:id", controller.UpdateProduct)
		protected.DELETE("/product/:id", controller.DeleteProduct)

		protected.POST("/customer", controller.CreateCustomer)
		protected.PUT("/customer/:id", controller.UpdateCustomer)
		protected.DELETE("/customer/:id", controller.DeleteCustomer)

		protected.POST("/supplier", controller.CreateSupplier)
		protected.PUT("/supplier/:id", controller.UpdateSupplier)
		protected.DELETE("/supplier/:id", controller.DeleteSupplier)

		protected.GET("/auth/me", controller.GetCurrentUser)
	}

	server.Run(":8080")
}
