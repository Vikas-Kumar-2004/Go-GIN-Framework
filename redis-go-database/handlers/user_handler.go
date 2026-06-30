package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go-redis/models"
	"gorm.io/gorm"
)

type UserHandler struct {
	DB  *gorm.DB
	RDB *redis.Client
	Ctx context.Context
}

func NewUserHandler(db *gorm.DB, rdb *redis.Client, ctx context.Context) *UserHandler {
	return &UserHandler{DB: db, RDB: rdb, Ctx: ctx}
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	val, err := h.RDB.Get(h.Ctx, "all_users").Result()
	if err == redis.Nil {
		// databse se data fetch kiya 
		var users []models.User
		if err := h.DB.Find(&users).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "DB Error"})
			return
		}
		// data redus me dalna ha 
		data, _ := json.Marshal(users)
		h.RDB.Set(h.Ctx, "all_users", data, 10*time.Minute)// 10 min tak redis ki key expire na ho
		c.JSON(http.StatusOK, users)
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Redis Error"})
		return
	}

	var users []models.User
	if err := json.Unmarshal([]byte(val), &users); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse cached data"})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	u := new(models.User)
	if err := c.ShouldBindJSON(u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Request"})
		return
	}

	var lastUser models.User
	if err := h.DB.Order("id desc").First(&lastUser).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB Error"})
		return
	}
	u.ID = lastUser.ID + 1

	if err := h.DB.Create(u).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "DB Error"})
		return
	}

	var users []models.User
	if err := h.DB.Find(&users).Error; err == nil {
		data, _ := json.Marshal(users)
		h.RDB.Set(h.Ctx, "all_users", data, 10*time.Minute)
	}

	data, _ := json.Marshal(u)
	h.RDB.Set(h.Ctx, fmt.Sprintf("user:%d", u.ID), data, 10*time.Minute)

	c.JSON(http.StatusCreated, u)
}