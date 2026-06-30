package service

import (
	"context"

	"vendor-app/internal/organization/domain"
	"vendor-app/internal/organization/repository"
)

type EmployeeService interface {
	Create(ctx context.Context, in domain.CreateEmployeeInput) (*domain.Employee, error)
	GetAll(ctx context.Context) ([]domain.Employee, error)
	GetByID(ctx context.Context, id string) (*domain.Employee, error)
	Update(ctx context.Context, id string, in domain.UpdateEmployeeInput) (*domain.Employee, error)
	Delete(ctx context.Context, id string) error
}

type employeeService struct {
	repo repository.EmployeeRepository
}

func NewEmployeeService(repo repository.EmployeeRepository) EmployeeService {
	return &employeeService{repo: repo}
}

func (s *employeeService) Create(ctx context.Context, input domain.CreateEmployeeInput) (*domain.Employee, error) {
	if input.Name == "" {
		return nil, domain.ErrValidation.WithMessage("name is required")
	}

	if input.Email == "" {
		return nil, domain.ErrValidation.WithMessage("email is required")
	}

	return s.repo.Create(ctx, input)
}

func (s *employeeService) GetAll(ctx context.Context) ([]domain.Employee, error) {
	return s.repo.GetAll(ctx)
}

func (s *employeeService) GetByID(ctx context.Context, id string) (*domain.Employee, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *employeeService) Update(ctx context.Context, id string, in domain.UpdateEmployeeInput) (*domain.Employee, error) {
	return s.repo.Update(ctx, id, in)
}

func (s *employeeService) Delete(ctx context.Context, id string) error {
	return s.repo.Delete(ctx, id)
}
