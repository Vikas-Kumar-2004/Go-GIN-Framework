package handlers

import (
	"01gin/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /albums
func GetAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, models.Albums)
}

// GET /albums/:id
func GetAlbumByID(c *gin.Context) {
	id := c.Param("id")

	for _, a := range models.Albums {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}
    // gin.H = map[string]interface{}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

// POST /albums
func PostAlbums(c *gin.Context) {
	var newAlbum models.Album
  // c.BindJSON :  read JSON from request and store it in struct / for data ,atch
	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	models.Albums = append(models.Albums, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

//PUT// albums

func UpdateAlbum(c *gin.Context) {
	id := c.Param("id")

	var updatedAlbum models.Album

	// bind incoming JSON
	if err := c.BindJSON(&updatedAlbum); err != nil {
		return
	}

	for i, a := range models.Albums {
		if a.ID == id {
			// keep same ID (optional but recommended)
			updatedAlbum.ID = id

			// update album
			models.Albums[i] = updatedAlbum

			c.IndentedJSON(200, updatedAlbum)
			return
		}
	}

	// not found
	c.IndentedJSON(404, gin.H{"message": "album not found"})
}

// DELETE //albums 
func DeleteAlbum(c *gin.Context) {
	id := c.Param("id")

	for i, a := range models.Albums {
		if a.ID == id {
			// remove item from slice
			models.Albums = append(models.Albums[:i], models.Albums[i+1:]...)

			c.IndentedJSON(200, gin.H{"message": "album deleted"})
			return
		}
	}

	// not found
	c.IndentedJSON(404, gin.H{"message": "album not found"})
}

// Patch/albums

func PatchAlbum(c *gin.Context) {
	id := c.Param("id")

	// use map for partial update
	var updateData map[string]interface{} /// Interface = a type that defines behavior (methods), not data, interface{} → value can be any type

	// bind JSON to map
	if err := c.BindJSON(&updateData); err != nil {
		return
	}

	for i, a := range models.Albums {
		if a.ID == id {

			// update only provided fields
			if title, ok := updateData["title"].(string); ok {
				models.Albums[i].Title = title
			}

			if artist, ok := updateData["artist"].(string); ok {
				models.Albums[i].Artist = artist
			}

			if price, ok := updateData["price"].(float64); ok {
				models.Albums[i].Price = price
			}

			c.IndentedJSON(200, models.Albums[i])
			return
		}
	}

	// not found
	c.IndentedJSON(404, gin.H{"message": "album not found"})
}
