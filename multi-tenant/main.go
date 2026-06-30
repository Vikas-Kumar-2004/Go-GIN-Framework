package main

import (
	"multi-tenant/config"
	"multi-tenant/handlers"
	"multi-tenant/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	config.InitDB()

	r := gin.Default()

	// Public routes
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.JWTMiddleware())
	{
		api.POST("/admin", handlers.AdminDashboard)
		api.POST("/tenant", handlers.TenantDashboard)
		api.POST("/employee", handlers.EmployeeDashboard)
	}

	r.Run(":8080")
}
