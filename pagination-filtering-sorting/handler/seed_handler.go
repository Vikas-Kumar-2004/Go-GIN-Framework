package handler

import (
	"net/http"

	"pagination-work/config"
	"pagination-work/models"

	"github.com/gin-gonic/gin"
)

func SeedData(c *gin.Context) {

	sample := []models.Product{
		{
			Name:        "iPhone 16",
			Category:    "Mobile",
			Price:       999.99,
			Description: "Apple smartphone",
		},
		{
			Name:        "Samsung S25",
			Category:    "Mobile",
			Price:       899.99,
			Description: "Samsung flagship smartphone",
		},
		{
			Name:        "OnePlus 13",
			Category:    "Mobile",
			Price:       799.99,
			Description: "Fast Android smartphone",
		},
		{
			Name:        "Google Pixel 10",
			Category:    "Mobile",
			Price:       949.99,
			Description: "Google AI smartphone",
		},
		{
			Name:        "Xiaomi Note 15",
			Category:    "Mobile",
			Price:       499.99,
			Description: "Budget Android phone",
		},
		{
			Name:        "MacBook Pro",
			Category:    "Laptop",
			Price:       1999.99,
			Description: "Apple laptop",
		},
		{
			Name:        "Dell XPS 15",
			Category:    "Laptop",
			Price:       1599.99,
			Description: "Premium Windows laptop",
		},
		{
			Name:        "HP Pavilion",
			Category:    "Laptop",
			Price:       899.99,
			Description: "Student friendly laptop",
		},
		{
			Name:        "Lenovo Legion 5",
			Category:    "Laptop",
			Price:       1299.99,
			Description: "Gaming laptop",
		},
		{
			Name:        "Asus ROG Strix",
			Category:    "Laptop",
			Price:       1799.99,
			Description: "High performance gaming laptop",
		},
		{
			Name:        "Boat Rockerz",
			Category:    "Headphones",
			Price:       49.99,
			Description: "Wireless headphones",
		},
		{
			Name:        "Sony WH-1000XM5",
			Category:    "Headphones",
			Price:       399.99,
			Description: "Noise cancelling headphones",
		},
		{
			Name:        "AirPods Pro",
			Category:    "Headphones",
			Price:       249.99,
			Description: "Apple wireless earbuds",
		},
		{
			Name:        "JBL Tune 760",
			Category:    "Headphones",
			Price:       99.99,
			Description: "Bluetooth headphones",
		},
		{
			Name:        "Logitech MX Master 3",
			Category:    "Accessories",
			Price:       119.99,
			Description: "Wireless productivity mouse",
		},
		{
			Name:        "Mechanical Keyboard K8",
			Category:    "Accessories",
			Price:       89.99,
			Description: "RGB mechanical keyboard",
		},
		{
			Name:        "Samsung 27 Monitor",
			Category:    "Monitor",
			Price:       299.99,
			Description: "4K UHD monitor",
		},
		{
			Name:        "LG Ultrawide Monitor",
			Category:    "Monitor",
			Price:       499.99,
			Description: "Ultrawide gaming monitor",
		},
		{
			Name:        "iPad Air",
			Category:    "Tablet",
			Price:       699.99,
			Description: "Apple tablet device",
		},
		{
			Name:        "Amazon Kindle",
			Category:    "Tablet",
			Price:       149.99,
			Description: "E-book reader tablet",
		},
	}

	config.DB.Create(&sample)

	c.JSON(http.StatusOK, gin.H{
		"message": "Seed data inserted successfully",
		"data":    sample,
	})
}
