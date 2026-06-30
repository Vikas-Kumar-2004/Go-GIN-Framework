package models

import "time"

// --- MODELS (Database Layer) ---
type User struct {
	ID           int
	Username     string
	Email        string
	PasswordHash string // We store the hash, never the plain password
	CreatedAt    time.Time
}

// Simulated Database
var UserDB = make(map[string]User)
var IdCounter = 1

// --- DTOs (Data Transfer Objects) ---

// RegisterRequest: What we get FROM the user
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// UserResponse: What we send TO the user (No Password here!)
type UserResponse struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}
