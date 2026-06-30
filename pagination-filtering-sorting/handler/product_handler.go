package handler

import (
	"fmt"
	"net/http"
	"pagination-work/config"
	"pagination-work/models"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetProduct(c *gin.Context) {

	pageParam := c.Query("page")
	limitParam := c.Query("limit")
	sortField := c.Query("sortField")
	sortOrder := c.Query("sortOrder")
	filter := c.Query("filter")

	// default values
	page := 1
	limit := 5

	// convert page
	if p, err := strconv.Atoi(pageParam); err == nil && p > 0 {
		page = p
	}

	// convert limit
	if l, err := strconv.Atoi(limitParam); err == nil && l > 0 {
		limit = l
	}

	offset := (page - 1) * limit

	query := config.DB.Model(&models.Product{})

	// filter
	if filter != "" {

		filterPattern := "%" + strings.ToLower(filter) + "%"

		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(category) LIKE ?",
			filterPattern,
			filterPattern,
		)
	}

	// sorting
	if sortField != "" {

		order := "asc"

		if strings.ToLower(sortOrder) == "desc" {
			order = "desc"
		}

		query = query.Order(fmt.Sprintf("%s %s", sortField, order))
	}

	// total count
	var total int64

	query.Count(&total)

	// fetch products
	var products []models.Product

	if err := query.
		Limit(limit).
		Offset(offset).
		Find(&products).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch data",
		})
		return
	}

	totalPages := (int(total) + limit - 1) / limit

	c.JSON(http.StatusOK, gin.H{
		"page":        page,
		"limit":       limit,
		"total_items": total,
		"total_pages": totalPages,
		"data":        products,
	})
}
