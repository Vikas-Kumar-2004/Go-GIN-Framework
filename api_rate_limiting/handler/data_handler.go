package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type DataHandler struct{}

func NewDataHandler() *DataHandler {
	return &DataHandler{}
}

func (h *DataHandler) GetData(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Welcome to the data API",
		"time":    time.Now().Format(time.RFC3339),
	})
}