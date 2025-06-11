package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type aiController struct {
	api.Controller
	aiService service.AIService
}

func NewAIController(di do.Injector) api.Controller {
	return &aiController{
		aiService: do.MustInvoke[service.AIService](di),
	}
}

func (a *aiController) Register(g *echo.Group) {
	g = g.Group("/ai")
	g.POST("/feature-select", a.FeatureSelect)

}

func (a *aiController) FeatureSelect(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.FeatureSelect)
}
