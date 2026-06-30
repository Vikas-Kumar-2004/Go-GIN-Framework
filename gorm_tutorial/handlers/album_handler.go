package handlers

import (
	"net/http"

	"02gin/config"
	"02gin/models"

	"github.com/gin-gonic/gin"
)

// GET all
func GetAlbums(c *gin.Context) {
	var albums []models.Album
	config.DB.Find(&albums)

	c.JSON(http.StatusOK, albums)
}

// POST
func PostAlbums(c *gin.Context) {
	var album models.Album

	if err := c.BindJSON(&album); err != nil {
		return
	}

	config.DB.Create(&album)
	c.JSON(http.StatusCreated, album)
}

// GET by ID
func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")
	var album models.Album

	if err := config.DB.First(&album, id).Error; err != nil {
		c.JSON(404, gin.H{"message": "album not found"})
		return
	}

	c.JSON(200, album)
}

// PUT (full update)
func UpdateAlbum(c *gin.Context) {
	id := c.Param("id")
	var album models.Album

	if err := config.DB.First(&album, id).Error; err != nil {
		c.JSON(404, gin.H{"message": "album not found"})
		return
	}

	var input models.Album
	if err := c.BindJSON(&input); err != nil {
		return
	}

	album.Title = input.Title
	album.Artist = input.Artist
	album.Price = input.Price

	config.DB.Save(&album)

	c.JSON(200, album)
}

// PATCH (partial update)
func PatchAlbum(c *gin.Context) {
	id := c.Param("id")
	var album models.Album

	if err := config.DB.First(&album, id).Error; err != nil {
		c.JSON(404, gin.H{"message": "album not found"})
		return
	}

	var input map[string]interface{}
	if err := c.BindJSON(&input); err != nil {
		return
	}

	config.DB.Model(&album).Updates(input)

	c.JSON(200, album)
}

// DELETE
func DeleteAlbum(c *gin.Context) {
	id := c.Param("id")
	var album models.Album

	if err := config.DB.First(&album, id).Error; err != nil {
		c.JSON(404, gin.H{"message": "album not found"})
		return
	}

	config.DB.Delete(&album)
	c.JSON(200, gin.H{"message": "deleted"})
}
