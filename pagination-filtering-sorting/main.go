package main

import (
	"pagination-work/config"
	"pagination-work/handler"

	"github.com/gin-gonic/gin"
)

func main() {

	config.InitDB()

	r := gin.Default()

	r.POST("/seed-data", handler.SeedData)
	r.GET("/products",handler.GetProduct)

	r.Run()
}