package repository

import (
	"api_rate_limiting/domain"

	"gorm.io/gorm"
)

type rateLimitRepository struct {
	db *gorm.DB
}

func NewRateLimitRepository(db *gorm.DB) domain.RateLimitRepository {
	return &rateLimitRepository{db: db}
}

func (r *rateLimitRepository) FindByKey(key string) (*domain.RateLimit, error) {
	var rl domain.RateLimit
	err := r.db.First(&rl, "key = ?", key).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &rl, nil
}

func (r *rateLimitRepository) Save(rl *domain.RateLimit) error {
	return r.db.Save(rl).Error
}
