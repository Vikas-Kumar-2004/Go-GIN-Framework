package errors

import (
	"errors"
	"fmt"
)

// AppError is a custom error type that supports custom messages
type AppError struct {
	Code    string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Code
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) GetCode() string {
	return e.Code
}

func (e *AppError) GetStatus() int {
	switch e.Code {
	case "NOT_FOUND":
		return 404 // http.StatusNotFound
	case "ALREADY_EXISTS", "CONFLICT":
		return 409 // http.StatusConflict
	case "UNAUTHORIZED":
		return 401 // http.StatusUnauthorized
	case "FORBIDDEN", "USER_NOT_IN_ORG":
		return 403 // http.StatusForbidden
	case "VALIDATION_ERROR":
		return 400 // http.StatusBadRequest
	case "NOT_IMPLEMENTED":
		return 501 // http.StatusNotImplemented
	default:
		return 500 // http.StatusInternalServerError
	}
}

func (e *AppError) WithMessage(msg string) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: msg,
		Err:     e.Err,
	}
}

func (e *AppError) WithMessagef(format string, args ...any) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: fmt.Sprintf(format, args...),
		Err:     e.Err,
	}
}

func (e *AppError) WithCause(err error) *AppError {
	return &AppError{
		Code:    e.Code,
		Message: e.Message,
		Err:     err,
	}
}

var (
	ErrNotFound      = &AppError{Code: "NOT_FOUND", Message: "resource not found"}
	ErrAlreadyExists = &AppError{Code: "ALREADY_EXISTS", Message: "resource already exists"}
	ErrUnauthorized  = &AppError{Code: "UNAUTHORIZED", Message: "unauthorized"}
	ErrForbidden     = &AppError{Code: "FORBIDDEN", Message: "forbidden"}
	ErrValidation    = &AppError{Code: "VALIDATION_ERROR", Message: "validation failed"}
	ErrInternal      = &AppError{Code: "INTERNAL_ERROR", Message: "internal server error"}
	ErrConflict      = &AppError{Code: "CONFLICT", Message: "conflict detected"}
	ErrUserNotInOrg  = &AppError{Code: "USER_NOT_IN_ORG", Message: "user not in organization"}
	ErrNotImplemented = &AppError{Code: "NOT_IMPLEMENTED", Message: "not implemented"}
)

// IsNotFound is a helper to check if an error is a NOT_FOUND error.
func IsNotFound(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "NOT_FOUND"
	}
	return false
}

// IsValidation is a helper to check if an error is a VALIDATION_ERROR error.
func IsValidation(err error) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Code == "VALIDATION_ERROR"
	}
	return false
}

type PaginatedResponse struct {
	Items interface{} `json:"items"`
	Total int         `json:"total"`
	Page  int         `json:"page"`
	Limit int         `json:"limit"`
	Pages int         `json:"pages"`
}
