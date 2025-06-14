package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type categoryController struct {
	api.Controller
	categoryService service.CategoryService
}

func NewCategoryController(di do.Injector) api.Controller {
	return &categoryController{
		categoryService: do.MustInvoke[service.CategoryService](di),
	}
}

func (p *categoryController) Register(g *echo.Group) {
	g = g.Group("/category")
	g.GET("", p.List)
}

// List godoc
//
//	@title		List categories
//	@summary	List categories
//	@id			list-categories
//	@tags		Category
//	@accept		json
//	@produce	json
//	@param		page	query		int		false	"Page"
//	@param		limit	query		int		false	"Limit"
//	@param		name	query		string	false	"Category name filter"
//	@success	200		{object}	api.Response[[]string]
//	@failure	400		{object}	api.Response[[]string]
//	@router		/category [get]
func (p *categoryController) List(c echo.Context) error {
	return api.Execute(c, p.categoryService.List)
}
