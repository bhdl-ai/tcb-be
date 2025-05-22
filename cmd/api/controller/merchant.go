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

// List
//
//	@title		List Merchant API
//	@summary	List Merchant API
//	@id			list-merchant
//	@tags		Merchant
//	@accept		json
//	@produce	json
//	@param		code	query		string	false	"MerchantCode"
//	@success	200		{object}	api.Response[[]dto.Merchant]
//	@failure	400		{object}	api.Response[[]dto.Merchant]
//	@router		/merchant [get]
func (m *merchantController) List(c echo.Context) error {
	return api.Execute(c, m.merchantService.List)
}

// Create
//
//	@title		Create Merchant API
//	@summary	Create Merchant API
//	@id			create-merchant
//	@tags		Merchant
//	@accept		json
//	@produce	json
//	@param		merchant	body		dto.CreateMerchant	true	"CreateMerchantRequest"
//	@success	200			{object}	api.Response[dto.Merchant]
//	@failure	400			{object}	api.Response[dto.Merchant]
//	@router		/merchant [post]
func (m *merchantController) Create(c echo.Context) error {
	return api.Execute(c, m.merchantService.Create)
}
