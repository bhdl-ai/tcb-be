package errors

import (
	"errors"
	"fmt"
	"net/http"
)

type Error struct {
	base    error
	Code    int
	Message string
}

func (e *Error) WithMessage(message string) *Error {
	e.Message = message
	return e
}

func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return e.base.Error()
}

func (e *Error) Unwrap() error {
	return e.base
}

func Is(err error, target error) bool {
	return errors.Is(err, target)
}

func As(err error, target any) bool {
	return errors.As(err, target)
}

func New(template string, args ...any) error {
	return &Error{
		Code:    http.StatusInternalServerError,
		Message: fmt.Sprintf(template, args...),
	}
}

func BadRequest(template string, args ...any) error {
	return &Error{
		Code:    http.StatusBadRequest,
		Message: fmt.Sprintf(template, args...),
	}
}

func NotFound(template string, args ...any) error {
	return &Error{
		Code:    http.StatusNotFound,
		Message: fmt.Sprintf(template, args...),
	}
}

func Unauthorized(template string, args ...any) error {
	return &Error{
		Code:    http.StatusUnauthorized,
		Message: fmt.Sprintf(template, args...),
	}
}

func Forbidden(template string, args ...any) error {
	return &Error{
		Code:    http.StatusForbidden,
		Message: fmt.Sprintf(template, args...),
	}
}
