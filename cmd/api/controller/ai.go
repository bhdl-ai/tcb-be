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
	g.GET("/history", a.History)

}

// FeatureSelect godoc
//
//	@Summary		Feature Selection
//	@Description	Perform feature selection using AI
//	@ID				feature-select
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		ai.FeatureSelection		true	"Feature Selection Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/feature-select [post]
func (a *aiController) FeatureSelect(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.FeatureSelect)
}

func (a *aiController) History(c echo.Context) error {
	return api.Execute(c, a.aiService.History)
}
