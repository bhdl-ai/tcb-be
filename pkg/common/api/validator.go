package api

import (
	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type ValidateFn interface {
	Validate() error
}

type customValidator struct {
	validator *validator.Validate
}

func (v *customValidator) Validate(data any) error {
	if err := v.validator.Struct(data); err != nil {
		return err
	}
	if validatable, ok := data.(ValidateFn); ok {
		if err := validatable.Validate(); err != nil {
			return err
		}
	}
	return nil
}

func Validator() echo.Validator {
	return &customValidator{validator: validator.New()}
}
