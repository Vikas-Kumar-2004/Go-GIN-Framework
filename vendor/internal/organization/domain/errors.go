package domain

import "vendor-app/internal/infra/errors"

type AppError = errors.AppError

var (
	ErrNotFound       = errors.ErrNotFound
	ErrAlreadyExists  = errors.ErrAlreadyExists
	ErrUnauthorized   = errors.ErrUnauthorized
	ErrForbidden      = errors.ErrForbidden
	ErrValidation     = errors.ErrValidation
	ErrInternal       = errors.ErrInternal
	ErrConflict       = errors.ErrConflict
	ErrUserNotInOrg   = errors.ErrUserNotInOrg
	ErrNotImplemented = errors.ErrNotImplemented
)

func IsNotFound(err error) bool {
	return errors.IsNotFound(err)
}

type PaginatedResponse = errors.PaginatedResponse
