package main

import (
	"context"
	"log"

	"go-redis/config"
	"go-redis/handlers"
	"go-redis/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found")
	}

	ctx := context.Background()

	db := config.InitDB()
	rdb := config.InitRedis(ctx)

	userHandler := handlers.NewUserHandler(db, rdb, ctx)

	r := gin.Default()
	routes.RegisterRoutes(r, userHandler)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
