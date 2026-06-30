package routes

import (
	"github.com/gin-gonic/gin"
	"go-redis/handlers"
)

func RegisterRoutes(r *gin.Engine, uh *handlers.UserHandler) {
	r.GET("/allUsers", uh.GetAllUsers)
	r.POST("/user", uh.CreateUser)
}