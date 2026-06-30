package domain

import "time"

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `json:"name"`
	APIKey    string    `gorm:"uniqueIndex;size:255" json:"api_key"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRepository interface {
	Create(user *User) error
}

type UserService interface {
	Signup(name string) (*User, error)
}