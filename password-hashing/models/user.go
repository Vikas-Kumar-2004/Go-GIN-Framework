package models

import (
	"github.com/google/uuid"
)

type User struct {
	ID uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid();primaryKey"`

	Name string `json:"name" gorm:"size:100;not null"`

	Email string `json:"email" gorm:"size:255;not null;uniqueIndex"`

	Password string `json:"password,omitempty" gorm:"type:text;not null"`
}
