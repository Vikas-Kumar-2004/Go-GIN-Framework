package main

import (
	"task_api/config"
	"task_api/models"
	"task_api/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	r := gin.Default()

	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.User{},
		&models.Task{},
	)
	routes.SetupRoutes(r)

	r.Run(":8080")
}
