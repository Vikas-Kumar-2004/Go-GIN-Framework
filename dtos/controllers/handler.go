package controllers

import (
	"dtos/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// --- HELPERS ---

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// --- HANDLERS ---

func RegisterHandler(c *gin.Context) {
	var input models.RegisterRequest

	// 1. Validate Input using DTO
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 2. Transform DTO to Model
	hashedPassword, _ := HashPassword(input.Password)

	newUser := models.User{
		ID:           models.IdCounter,
		Username:     input.Username,
		Email:        input.Email,
		PasswordHash: hashedPassword,
		CreatedAt:    time.Now(),
	}

	// 3. Save to "Database"
	models.UserDB[input.Email] = newUser
	models.IdCounter++

	// 4. Transform Model to Response DTO (Hiding the password)
	response := models.UserResponse{
		ID:        newUser.ID,
		Username:  newUser.Username,
		Email:     newUser.Email,
		CreatedAt: newUser.CreatedAt,
	}

	c.JSON(http.StatusCreated, response)
}
