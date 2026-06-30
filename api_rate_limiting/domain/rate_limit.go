package domain

import "time"

type RateLimit struct {
	Key         string    `gorm:"primaryKey;size:255"`
	Count       int
	WindowStart time.Time `gorm:"index"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type RateLimitRepository interface {
	FindByKey(key string) (*RateLimit, error)
	Save(rl *RateLimit) error
}