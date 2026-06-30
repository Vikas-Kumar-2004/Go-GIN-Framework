package main

import (
	"log"

	"hashing-work/config"
	"hashing-work/handler"
	"hashing-work/middleware"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {

	// load .env file

	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system env")
	}

	// init database
	config.InitDB()
	if err := config.InitJWT(); err != nil {
		log.Fatal(err)
	}

	r := gin.Default()

	// public routes
	r.POST("/register", handler.Register)
	r.POST("/login", handler.Login)

	// protected routes
	protected := r.Group("/user")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.GET("/profile", handler.Profile)
	}

	// start server
	r.Run(":8080")
}
