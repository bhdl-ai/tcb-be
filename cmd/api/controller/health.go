package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/connection"
)

type healthController struct {
	api.Controller
	postgres *connection.Postgres
	di       do.Injector
}

func NewHealthController(di do.Injector) api.Controller {
	return &healthController{
		postgres: do.MustInvoke[*connection.Postgres](di),
		di:       di,
	}
}

func (h *healthController) Register(g *echo.Group) {
	g = g.Group("/health")
	g.GET("", h.Check)
}

// Check
//
//	@title		Health Check API
//	@summary	Health Check API
//	@id			health-check
//	@tags		Health
//	@accept		json
//	@produce	json
//	@success	200	{object}	api.Response[any]
//	@failure	500	{object}	api.Response[any]
//	@router		/health [get]
func (h *healthController) Check(c echo.Context) error {
	mpErr := h.di.HealthCheck()
	for _, err := range mpErr {
		if err != nil {
			return api.Serve(c, api.InternalServerError("health check failed").WithData(mpErr), nil)
		}
	}
	return api.Serve(c, api.Success(mpErr).WithMessage("ok"), nil)
}
