package routes

import (
	controllers "task_api/controllers"
	"task_api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	// Root route (optional)
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API running"})
	})

	// Auth routes
	auth := router.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
	}

	// Task routes (protected)
	task := router.Group("/task")
	task.Use(middleware.AuthMiddleware())
	{
		task.POST("/", controllers.CreateTask)
		task.GET("/", controllers.GetTask)
	}
}
