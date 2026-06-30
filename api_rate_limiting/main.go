package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"api_rate_limiting/database"
	"api_rate_limiting/handler"
	"api_rate_limiting/middleware"
	"api_rate_limiting/repository"
	"api_rate_limiting/service"
)

func main() {


	// -- Infrastructure --
	db := database.NewPostgresDB()

	// -- Repositories --
	userRepo := repository.NewUserRepository(db)
	rateLimitRepo := repository.NewRateLimitRepository(db)

	// -- Services --
	userSvc := service.NewUserService(userRepo)
	rateLimitSvc := service.NewRateLimitService(rateLimitRepo, 15, 15*time.Second)

	// -- Handlers --
	userHandler := handler.NewUserHandler(userSvc)
	dataHandler := handler.NewDataHandler()

	// -- Middleware --
	rateLimiter := middleware.RateLimiter(rateLimitSvc, http.StatusForbidden)

	// -- Router --
	r := gin.Default()

	r.POST("/signup", userHandler.Signup)
	r.GET("/data", rateLimiter, dataHandler.GetData)

	log.Println("Server is running on :8080")

	if err := r.Run(":8080"); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}