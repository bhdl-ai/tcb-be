package api

import (
	"context"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler[DTO any] func(ctx context.Context, dto DTO) (IResponse, error)
type EchoHandler[DTO any] func(c echo.Context, dto DTO) (IResponse, error)

func Serve(c echo.Context, data IResponse, err error) error {
	if err != nil {
		resp := FromError(err)
		return c.JSON(resp.GetCode(), resp)
	}
	return c.JSON(data.GetCode(), data)
}

func Execute[DTO any](c echo.Context, h Handler[DTO]) error {
	var dto DTO
	if err := new(echo.DefaultBinder).BindHeaders(c, &dto); err != nil {
		return c.JSON(http.StatusBadRequest, BadRequest(err.Error()))
	}
	if err := c.Bind(&dto); err != nil {
		return c.JSON(http.StatusBadRequest, BadRequest(err.Error()))
	}
	if err := c.Validate(dto); err != nil {
		return c.JSON(http.StatusBadRequest, BadRequest(err.Error()))
	}
	resp, err := h(c.Request().Context(), dto)
	return Serve(c, resp, err)
}

func ExecuteInfo(c echo.Context, h func(ctx context.Context) (IResponse, error)) error {
	resp, err := h(c.Request().Context())
	return Serve(c, resp, err)
}

func ExecuteEcho[DTO any](c echo.Context, h EchoHandler[DTO]) error {
	var dto DTO
	if err := c.Bind(&dto); err != nil {
		return c.JSON(http.StatusBadRequest, BadRequest(err.Error()))
	}
	if err := c.Validate(dto); err != nil {
		return c.JSON(http.StatusBadRequest, BadRequest(err.Error()))
	}
	resp, err := h(c, dto)
	return Serve(c, resp, err)
}

func GetDTO[DTO interface{}](c echo.Context) (DTO, error) {
	var dto DTO
	if err := c.Bind(&dto); err != nil {
		return *new(DTO), err
	}
	if err := c.Validate(dto); err != nil {
		return *new(DTO), err
	}
	return dto, nil
}
