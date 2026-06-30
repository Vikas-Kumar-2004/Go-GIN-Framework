package main

import (
	"01gin/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	// setup routes
	routes.SetupRoutes(router)

	// run server
	router.Run("localhost:8080")
}
