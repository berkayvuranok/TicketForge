package apperrors

import (
	"errors"
	"fmt"
	"net/http"
)

type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
	Err        error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(statusCode int, code, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

func Wrap(err error, statusCode int, code, message string) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
		Err:        err,
	}
}

var (
	ErrNotFound            = New(http.StatusNotFound, "NOT_FOUND", "Resource not found")
	ErrUnauthorized        = New(http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized")
	ErrForbidden           = New(http.StatusForbidden, "FORBIDDEN", "Forbidden")
	ErrBadRequest          = New(http.StatusBadRequest, "BAD_REQUEST", "Bad request")
	ErrConflict            = New(http.StatusConflict, "CONFLICT", "Resource conflict")
	ErrValidation          = New(http.StatusUnprocessableEntity, "VALIDATION_ERROR", "Validation failed")
	ErrInternal            = New(http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	ErrTooManyRequests     = New(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many requests")
	ErrInvalidCredentials  = New(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password")
	ErrTokenExpired        = New(http.StatusUnauthorized, "TOKEN_EXPIRED", "Token has expired")
	ErrTokenInvalid        = New(http.StatusUnauthorized, "TOKEN_INVALID", "Invalid token")
	ErrEmailNotVerified    = New(http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email not verified")
	ErrInsufficientSeats   = New(http.StatusConflict, "INSUFFICIENT_SEATS", "Not enough seats available")
	ErrReservationExpired  = New(http.StatusGone, "RESERVATION_EXPIRED", "Reservation has expired")
	ErrDuplicateEntry      = New(http.StatusConflict, "DUPLICATE_ENTRY", "Ticket already used")
	ErrPromoCodeInvalid    = New(http.StatusBadRequest, "PROMO_CODE_INVALID", "Invalid or expired promo code")
)

func IsAppError(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}

func FromError(err error) *AppError {
	if appErr, ok := IsAppError(err); ok {
		return appErr
	}
	return Wrap(err, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}
