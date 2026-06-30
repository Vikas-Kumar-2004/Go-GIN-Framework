package routes

import (
	"github.com/gin-gonic/gin"
	"01gin/handlers"
)

func SetupRoutes(router *gin.Engine) {
	router.GET("/albums", handlers.GetAlbums)
	router.POST("/albums", handlers.PostAlbums)
	router.GET("/albums/:id", handlers.GetAlbumByID)
	router.DELETE("/albums/:id", handlers.DeleteAlbum) 
	router.PUT("/albums/:id", handlers.UpdateAlbum)
	router.PATCH("/albums/:id", handlers.PatchAlbum)
}
