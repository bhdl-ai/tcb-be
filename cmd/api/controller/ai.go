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
	g.POST("/train-model-agent", a.TrainModelAgent)
	g.POST("/explain", a.Explain)
	g.POST("/feedback", a.FeedBack)
	g.POST("/inference", a.Inference)
	g.GET("/info", a.Info)
	g.POST("/etl", a.ETL)
	g.POST("/schema-analyze", a.SchemaAnalyze)
	g.POST("/code-clean", a.CodeClean)
}

// FeatureSelect godoc
//
//	@Summary		Feature Selection
//	@Description	Perform feature selection using AI
//	@ID				feature-select
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		dto.FeatureSelect		true	"Feature Selection Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/feature-select [post]
func (a *aiController) FeatureSelect(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.FeatureSelect)
}

// TrainModelAgent godoc
//
//	@Summary		Train Model Agent
//	@Description	Train a model agent using AI
//	@ID				train-model-agent
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		dto.TrainModelAgent		true	"Train Model Agent Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/train-model-agent [post]
func (a *aiController) TrainModelAgent(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.TrainModelAgent)
}

// Explain godoc
//
//	@Summary		Explain AI Model
//	@Description	Explain the AI model's behavior
//	@ID				ai-explain
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		dto.ExplainModel		true	"Explain Model Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/explain [post]
func (a *aiController) Explain(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.Explain)
}

// ETL godoc
//
//	@Summary		ETL Process
//	@Description	Perform ETL operations using AI
//	@ID				ai-etl
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		dto.ETL					true	"ETL Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/etl [post]
func (a *aiController) ETL(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.ETL)
}

// FeedBack godoc
//
//	@Summary		AI Feedback
//	@Description	Submit feedback for AI interactions
//	@ID				ai-feedback
//	@Tags			AI
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ai.FeedBack				true	"Feedback Request"
//	@Success		200		{object}	api.Response[any]		"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/feedback [post]
func (a *aiController) FeedBack(c echo.Context) error {
	return api.Execute(c, a.aiService.FeedBack)
}

// Inference godoc
//
//	@Summary		AI Inference
//	@Description	Perform inference using AI
//	@ID				ai-inference
//	@Tags			AI
//	@Accept			json
//	@Produce		json
//	@Param			request	body		ai.Inference			true	"Inference Request"
//	@Success		200		{object}	api.Response[any]		"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/inference [post]
func (a *aiController) Inference(c echo.Context) error {
	return api.Execute(c, a.aiService.Inference)
}

// Info godoc
//
//	@Summary		Get AI Info
//	@Description	Retrieve information about the AI service
//	@ID				ai-info
//	@Tags			AI
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	api.Response[ai.InfoResponse]	"Success Response"
//	@Failure		400	{object}	api.Response[string]			"Bad Request"
//	@Failure		500	{object}	api.Response[string]			"Internal Server Error"
//	@Router			/ai/info [get]
func (a *aiController) Info(c echo.Context) error {
	return api.ExecuteInfo(c, a.aiService.Info)
}

// SchemaAnalyze godoc
//
//	@Summary		Analyze Database Schema
//	@Description	Analyze the database schema using AI
//	@ID				ai-schema-analyze
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		dto.ETL					true	"Schema Analyze Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/schema-analyze [post]
func (a *aiController) SchemaAnalyze(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.SchemaAnalyze)
}

// CodeClean godoc
//
//	@Summary		Clean Code
//	@Description	Clean code using AI
//	@ID				ai-code-clean
//	@Tags			AI
//	@Accept			json
//	@Produce		text/event-stream
//	@Param			request	body		dto.CodeClean			true	"Code Clean Request"
//	@Success		200		{object}	api.Response[string]	"Success Response"
//	@Failure		400		{object}	api.Response[string]	"Bad Request"
//	@Failure		500		{object}	api.Response[string]	"Internal Server Error"
//	@Router			/ai/code-clean [post]
func (a *aiController) CodeClean(c echo.Context) error {
	return api.ExecuteEcho(c, a.aiService.CodeClean)
}
