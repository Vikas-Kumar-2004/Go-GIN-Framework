package service

import (
	"context"
	"errors"
	"fmt"

	"pgxpostgress/domain"
	"pgxpostgress/repository"
)

type OrderService interface {
	Create(ctx context.Context, o *domain.Order) error
	Get(ctx context.Context, id string) (*domain.Order, error)
	List(ctx context.Context) ([]domain.Order, error)
	Update(ctx context.Context, id string, status string) error
	Delete(ctx context.Context, id string) error
}

/* -------------------- Status Constants -------------------- */

const (
	StatusCreated    = "created"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"
)

/* -------------------- Sentinel Errors -------------------- */

var (
	ErrInvalidAmount  = errors.New("amount must be greater than 0")
	ErrEmptyOrderItem = errors.New("order must contain at least one item")
	ErrInvalidStatus  = errors.New("invalid order status")
)

/* -------------------- Service Implementation -------------------- */

type orderService struct {
	repo repository.OrderRepository
}

func NewOrderService(r repository.OrderRepository) OrderService {
	return &orderService{repo: r}
}

func (s *orderService) Create(ctx context.Context, o *domain.Order) error {
	if o.Amount <= 0 {
		return ErrInvalidAmount
	}

	if len(o.Items) == 0 {
		return ErrEmptyOrderItem
	}

	o.Status = StatusCreated

	return s.repo.Create(ctx, o)
}

func (s *orderService) Get(ctx context.Context, id string) (*domain.Order, error) {
	return s.repo.Get(ctx, id)
}

func (s *orderService) List(ctx context.Context) ([]domain.Order, error) {
	return s.repo.List(ctx)
}

func (s *orderService) Update(ctx context.Context, id string, status string) error {
	if err := validateStatus(status); err != nil {
		return err
	}

	return s.repo.Update(ctx, id, status)
}

func (s *orderService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}

/* -------------------- Helpers -------------------- */

func validateStatus(status string) error {
	switch status {
	case StatusCreated, StatusProcessing, StatusCompleted, StatusCancelled:
		return nil
	default:
		return fmt.Errorf("%w: %s", ErrInvalidStatus, status)
	}
}