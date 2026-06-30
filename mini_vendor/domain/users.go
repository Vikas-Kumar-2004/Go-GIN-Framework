package domain

import (
	"time"

	"github.com/google/uuid"
)

// User is the core domain entity stored in the database
type User struct {
	ID        uuid.UUID `db:"id"`
	Name      string    `db:"name"`
	Email     string    `db:"email"`
	Password  string    `db:"password"`
	Phone     string    `db:"phone"`
	Age       int       `db:"age"`
	City      string    `db:"city"`
	Country   string    `db:"country"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// CreateUserRequest DTO for user creation
type CreateUserRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Phone    string `json:"phone" binding:"required"`
	Age      int    `json:"age" binding:"required,min=0,max=150"`
	City     string `json:"city" binding:"required"`
	Country  string `json:"country" binding:"required"`
}

// UpdateUserRequest DTO for user updates
type UpdateUserRequest struct {
	Name    string `json:"name" binding:"omitempty"`
	Email   string `json:"email" binding:"omitempty,email"`
	Phone   string `json:"phone" binding:"omitempty"`
	Age     int    `json:"age" binding:"omitempty,min=0,max=150"`
	City    string `json:"city" binding:"omitempty"`
	Country string `json:"country" binding:"omitempty"`
}

// UserResponse DTO for user responses (excludes password)
type UserResponse struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Age       int    `json:"age"`
	Country   string `json:"country"`
	City      string `json:"city"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}