package domain

import (
	"time"
)

type Employee struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Salary    float64   `json:"salary"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateEmployeeInput struct {
	Name   string  `json:"name" binding:"required"`
	Email  string  `json:"email" binding:"required,email"`
	Role   string  `json:"role" binding:"required"`
	Salary float64 `json:"salary" binding:"gte=0"`
}

type UpdateEmployeeInput struct {
	Name   string   `json:"name"`
	Email  string   `json:"email" binding:"omitempty,email"`
	Role   string   `json:"role"`
	Salary *float64 `json:"salary" binding:"omitempty,gte=0"`
}
