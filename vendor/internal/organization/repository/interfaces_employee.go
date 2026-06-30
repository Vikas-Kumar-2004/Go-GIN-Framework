package repository

import (
	"context"

	"vendor-app/internal/organization/domain"
)

type EmployeeRepository interface {
	Create(ctx context.Context, in domain.CreateEmployeeInput) (*domain.Employee, error)
	GetAll(ctx context.Context) ([]domain.Employee, error)
	GetByID(ctx context.Context, id string) (*domain.Employee, error)
	Update(ctx context.Context, id string, in domain.UpdateEmployeeInput) (*domain.Employee, error)
	Delete(ctx context.Context, id string) error
}
