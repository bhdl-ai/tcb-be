package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type merchantController struct {
	api.Controller
	merchantService service.MerchantService
}

func NewMerchantController(di do.Injector) api.Controller {
	return &merchantController{
		merchantService: do.MustInvoke[service.MerchantService](di),
	}
}

func (m *merchantController) Register(g *echo.Group) {
	g = g.Group("/merchant")
	g.GET("", m.List)
}

func (m *merchantController) List(c echo.Context) error {
	return api.Execute(c, m.merchantService.List)
}

func (m *merchantController) Create(c echo.Context) error {
	return api.Execute(c, m.merchantService.Create)
}
