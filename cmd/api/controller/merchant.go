package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type MerchantController struct {
	api.Controller
	merchantService service.MerchantService
}

func NewMerchantController(di do.Injector) api.Controller {
	return &MerchantController{
		merchantService: do.MustInvoke[service.MerchantService](di),
	}
}

func (m *MerchantController) Register(g *echo.Group) {
	g = g.Group("/merchant")
	g.GET("", m.List)
}

func (m *MerchantController) List(c echo.Context) error {
	return api.Execute(c, m.merchantService.List)
}

func (m *MerchantController) Create(c echo.Context) error {
	return api.Execute(c, m.merchantService.Create)
}
