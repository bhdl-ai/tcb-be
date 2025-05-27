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
}

func NewHealthController(di do.Injector) api.Controller {
	return &healthController{
		postgres: do.MustInvoke[*connection.Postgres](di),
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
	if err := h.postgres.HealthCheck(); err != nil {
		return api.Execute(c, func(ctx echo.Context, _ any) (api.IResponse, error) {
			return api.InternalServerError("database health check failed"), nil
		})
	}
	return api.Execute(c, func(ctx echo.Context, _ any) (api.IResponse, error) {
		return api.Info("healthy"), nil
	})
} 