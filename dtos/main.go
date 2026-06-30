package main

import (
	"dtos/controllers"
	"dtos/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()
	r.GET("/", func(c *gin.Context) {
		fmt.Println("Hello vikas")
	})

	r.POST("/register", controllers.RegisterHandler)

	// Route to see all users (demonstrating DTO mapping for lists)
	r.GET("/users", func(c *gin.Context) {
		var list []models.UserResponse
		for _, u := range models.UserDB {
			list = append(list, models.UserResponse{
				ID:       u.ID,
				Username: u.Username,
				Email:    u.Email,
			})
		}
		c.JSON(http.StatusOK, list)
	})

	r.Run(":8080")
}
