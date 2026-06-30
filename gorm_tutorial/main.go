package main

import (
	"02gin/config"
	"02gin/models"
	"02gin/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	godotenv.Load()
	config.ConnectDB()
	config.DB.AutoMigrate(&models.Album{})

	router := gin.Default()

	// setup routes
	routes.SetupRoutes(router)

	// run server
	router.Run("localhost:8080")
}
