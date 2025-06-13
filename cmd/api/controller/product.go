package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type productController struct {
	api.Controller
	productService service.ProductService
}

func NewProductController(di do.Injector) api.Controller {
	return &productController{
		productService: do.MustInvoke[service.ProductService](di),
	}
}

func (p *productController) Register(g *echo.Group) {
	g = g.Group("/product")
	g.GET("", p.List)
}

// List
//
//	@title		List products
//	@summary	List products
//	@id			list-products
//	@tags		Product
//	@accept		json
//	@produce	json
//	@param		page	query		int	false	"Page"
//	@param		limit	query		int	false	"Limit"
//	@success	200		{object}	api.Response[[]dto.Product]
//	@failure	400		{object}	api.Response[[]dto.Product]
//	@router		/product [get]
func (p *productController) List(c echo.Context) error {
	return api.Execute(c, p.productService.List)
}
