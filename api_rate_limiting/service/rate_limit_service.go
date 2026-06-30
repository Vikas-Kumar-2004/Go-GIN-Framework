package service

import (
	"time"

	"api_rate_limiting/domain"
)

type RateLimitService interface {
	Check(key string) (allowed bool, retryAfter int, err error)
}

type rateLimitService struct {
	repo   domain.RateLimitRepository
	limit  int
	window time.Duration
}

func NewRateLimitService(repo domain.RateLimitRepository, limit int, window time.Duration) RateLimitService {
	return &rateLimitService{
		repo:   repo,
		limit:  limit,
		window: window,
	}
}

func (s *rateLimitService) Check(key string) (bool, int, error) {
	now := time.Now().UTC()

	rl, err := s.repo.FindByKey(key)
	if err != nil {
		return false, 0, err
	}

	// First request or window expired — reset
	if rl == nil || now.Sub(rl.WindowStart) >= s.window {
		newRL := &domain.RateLimit{
			Key:         key,
			Count:       1,
			WindowStart: now,
		}
		if err := s.repo.Save(newRL); err != nil {
			return false, 0, err
		}
		return true, 0, nil
	}

	// Limit exceeded
	if rl.Count >= s.limit {
		retryAfter := int(s.window.Seconds()) - int(now.Sub(rl.WindowStart).Seconds())
		return false, retryAfter, nil
	}

	// Increment count
	rl.Count++
	if err := s.repo.Save(rl); err != nil {
		return false, 0, err
	}

	return true, 0, nil
}
