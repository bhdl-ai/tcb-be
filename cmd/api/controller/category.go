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
	g.GET("/score-boost", p.ListScoreBoost)
	g.PUT("/:category_id/score-boost", p.EditScoreBoost)
	g.GET("/weight", p.ListLikelihoodWeights)
	g.PUT("/field/:field/weight", p.EditLikelihoodWeight)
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

// ListScoreBoost godoc
//
//	@title		List category score boosts
//	@summary	List category score boosts
//	@id			list-category-score-boosts
//	@tags		Category
//	@accept		json
//	@produce	json
//	@param		page		query		int		false	"Page"
//	@param		limit		query		int		false	"Limit"
//	@param		category_id	query		string	false	"Category ID filter"
//	@success	200			{object}	api.Response[[]dto.CategoryScoreBoost]
//	@failure	400			{object}	api.Response[[]dto.CategoryScoreBoost]
//	@router		/category/score-boost [get]
func (p *categoryController) ListScoreBoost(c echo.Context) error {
	return api.Execute(c, p.categoryService.ListScoreBoost)
}

// EditScoreBoost godoc
//
//	@title		Edit category score boost
//	@summary	Edit category score boost
//	@id			edit-category-score-boost
//	@tags		Category
//	@accept		json
//	@produce	json
//	@param		category_id	path		string						true	"Category ID"
//	@param		body		body		dto.EditCategoryScoreBoost	true	"Edit category score boost request"
//	@success	200			{object}	api.Response[[]dto.CategoryScoreBoost]
//	@failure	400			{object}	api.Response[[]dto.CategoryScoreBoost]
//	@router		/category/{category_id}/score-boost [put]
func (p *categoryController) EditScoreBoost(c echo.Context) error {
	return api.Execute(c, p.categoryService.EditScoreBoost)
}

// ListLikelihoodWeights godoc
//
//	@title		List likelihood weights
//	@summary	List likelihood weights
//	@id			list-likelihood-weights
//	@tags		Category
//	@accept		json
//	@produce	json
//	@param		page	query		int		false	"Page"
//	@param		limit	query		int		false	"Limit"
//	@param		field	query		string	false	"Field filter"
//	@success	200		{object}	api.Response[[]dto.LikelihoodWeight]
//	@failure	400		{object}	api.Response[[]dto.LikelihoodWeight]
//	@router		/category/weight [get]
func (p *categoryController) ListLikelihoodWeights(c echo.Context) error {
	return api.Execute(c, p.categoryService.ListLikelihoodWeights)
}

// EditLikelihoodWeight godoc
//
//	@title		Edit likelihood weight
//	@summary	Edit likelihood weight
//	@id			edit-likelihood-weight
//	@tags		Category
//	@accept		json
//	@produce	json
//	@param		field	path		string						true	"Field"
//	@param		body	body		dto.EditLikelihoodWeight	true	"Edit likelihood weight request"
//	@success	200		{object}	api.Response[dto.LikelihoodWeight]
//	@failure	400		{object}	api.Response[dto.LikelihoodWeight]
//	@router		/category/field/{field}/weight [put]
func (p *categoryController) EditLikelihoodWeight(c echo.Context) error {
	return api.Execute(c, p.categoryService.EditLikelihoodWeight)
}
