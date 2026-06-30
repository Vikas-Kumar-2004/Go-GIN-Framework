package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vendor-app/internal/organization/domain"
	"vendor-app/internal/organization/repository"
)

type employeeRepository struct {
	db *pgxpool.Pool
}

// Dependency Injection:
// main/router -> repository -> database
func NewEmployeeRepository(db *pgxpool.Pool) repository.EmployeeRepository {
	return &employeeRepository{db: db}
}

// scanEmployee is a reusable helper function
// that converts database rows into Employee struct.
// Avoids duplicate Scan() code in:
// - Create- GetByID- Update
func scanEmployee(row pgx.Row) (*domain.Employee, error) {
	var emp domain.Employee
	err := row.Scan(
		&emp.ID,
		&emp.Name,
		&emp.Email,
		&emp.Role,
		&emp.Salary,
		&emp.CreatedAt,
		&emp.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, pgx.ErrNoRows
	}
	return &emp, err
}

func (r *employeeRepository) Create(ctx context.Context, in domain.CreateEmployeeInput) (*domain.Employee, error) {
	const q = `
		INSERT INTO employees (name, email, role, salary)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, role, salary, created_at, updated_at`

	return scanEmployee(r.db.QueryRow(ctx, q, in.Name, in.Email, in.Role, in.Salary))
}

func (r *employeeRepository) GetAll(ctx context.Context) ([]domain.Employee, error) {
	const q = `
		SELECT id, name, email, role, salary, created_at, updated_at
		FROM employees
		ORDER BY created_at DESC`
	// Query returns multiple rows
	rows, err := r.db.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	// Always close rows to avoid memory leaks
	defer rows.Close()

	employees := []domain.Employee{}
	// Iterate through all rows
	for rows.Next() {
		emp, err := scanEmployee(rows)
		if err != nil {
			return nil, err
		}
		employees = append(employees, *emp)
	}

	return employees, rows.Err()
}

func (r *employeeRepository) GetByID(ctx context.Context, id string) (*domain.Employee, error) {
	const q = `
		SELECT id, name, email, role, salary, created_at, updated_at
		FROM employees
		WHERE id = $1`

	return scanEmployee(r.db.QueryRow(ctx, q, id))
}

func (r *employeeRepository) Update(ctx context.Context, id string, in domain.UpdateEmployeeInput) (*domain.Employee, error) {
	const q = `
		UPDATE employees
		SET
			name = COALESCE(NULLIF($2, ''), name),
			email = COALESCE(NULLIF($3, ''), email),
			role = COALESCE(NULLIF($4, ''), role),
			salary = COALESCE($5, salary),
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, role, salary, created_at, updated_at`

	return scanEmployee(r.db.QueryRow(ctx, q, id, in.Name, in.Email, in.Role, in.Salary))
}

func (r *employeeRepository) Delete(ctx context.Context, id string) error {
	// Exec is used when no rows are returned
	tag, err := r.db.Exec(ctx, `DELETE FROM employees WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}
