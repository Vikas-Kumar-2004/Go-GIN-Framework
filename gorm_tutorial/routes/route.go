package routes

import (
	"02gin/handlers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/albums", handlers.GetAlbums)
	r.POST("/albums", handlers.PostAlbums)
	r.GET("/albums/:id", handlers.GetAlbumByID)
	r.PUT("/albums/:id", handlers.UpdateAlbum)
	r.PATCH("/albums/:id", handlers.PatchAlbum)
	r.DELETE("/albums/:id", handlers.DeleteAlbum)
}
