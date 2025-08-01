package errors

import (
	"fmt"
	"net/http"
)

// Error types
const (
	TypeValidationError      = "validation-error"
	TypeNotFoundError        = "not-found-error"
	TypeUnauthorizedError    = "unauthorized-error"
	TypeForbiddenError       = "forbidden-error"
	TypeConflictError        = "conflict-error"
	TypeBadRequestError      = "bad-request-error"
	TypeInternalError        = "internal-error"
	TypeTooManyRequestsError = "too-many-requests-error"
)

// AppError represents an application error
type AppError struct {
	Type     string            `json:"type"`
	Title    string            `json:"title"`
	Status   int               `json:"status"`
	Detail   string            `json:"detail"`
	Instance string            `json:"instance,omitempty"`
	Errors   []ValidationError `json:"errors,omitempty"`
}

// ValidationError represents a field validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Error implements the error interface
func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Title, e.Detail)
}

// NewValidationError creates a new validation error
func NewValidationError(errors []ValidationError) *AppError {
	return &AppError{
		Type:   TypeValidationError,
		Title:  "Validation Error",
		Status: http.StatusBadRequest,
		Detail: "One or more validation errors occurred",
		Errors: errors,
	}
}

// NewNotFoundError creates a new not found error
func NewNotFoundError(resource string) *AppError {
	return &AppError{
		Type:   TypeNotFoundError,
		Title:  "Resource Not Found",
		Status: http.StatusNotFound,
		Detail: fmt.Sprintf("%s not found", resource),
	}
}

// NewUnauthorizedError creates a new unauthorized error
func NewUnauthorizedError(detail string) *AppError {
	return &AppError{
		Type:   TypeUnauthorizedError,
		Title:  "Unauthorized",
		Status: http.StatusUnauthorized,
		Detail: detail,
	}
}

// NewForbiddenError creates a new forbidden error
func NewForbiddenError(detail string) *AppError {
	return &AppError{
		Type:   TypeForbiddenError,
		Title:  "Forbidden",
		Status: http.StatusForbidden,
		Detail: detail,
	}
}

// NewConflictError creates a new conflict error
func NewConflictError(resource string, detail string) *AppError {
	return &AppError{
		Type:   TypeConflictError,
		Title:  "Resource Conflict",
		Status: http.StatusConflict,
		Detail: fmt.Sprintf("Conflict with %s: %s", resource, detail),
	}
}

// NewBadRequestError creates a new bad request error
func NewBadRequestError(detail string) *AppError {
	return &AppError{
		Type:   TypeBadRequestError,
		Title:  "Bad Request",
		Status: http.StatusBadRequest,
		Detail: detail,
	}
}

// NewInternalError creates a new internal server error
func NewInternalError(detail string) *AppError {
	return &AppError{
		Type:   TypeInternalError,
		Title:  "Internal Server Error",
		Status: http.StatusInternalServerError,
		Detail: detail,
	}
}

// NewTooManyRequestsError creates a new too many requests error
func NewTooManyRequestsError(detail string) *AppError {
	return &AppError{
		Type:   TypeTooManyRequestsError,
		Title:  "Too Many Requests",
		Status: http.StatusTooManyRequests,
		Detail: detail,
	}
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) (*AppError, bool) {
	appErr, ok := err.(*AppError)
	return appErr, ok
}
