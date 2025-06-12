package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type threadController struct {
	api.Controller
	threadService service.ThreadService
}

func NewThreadController(di do.Injector) api.Controller {
	return &threadController{
		threadService: do.MustInvoke[service.ThreadService](di),
	}
}

func (t *threadController) Register(e *echo.Group) {
	e = e.Group("/thread")
	e.GET("", t.List)
	e.POST("", t.Create)
}

// List godoc
//
//	@Summary		List threads
//	@Description	List threads
//	@Tags			Thread
//	@Accept			json
//	@Produce		json
//	@param			page		query		int							false	"Page"
//	@param			limit		query		int							false	"Limit"
//	@param			name		query		string						false	"Name"
//	@param			thread_id	query		string						false	"Thread ID"
//	@Success		200			{object}	api.Response[[]dto.Thread]	"Success"
//	@Failure		400			{object}	api.Response[[]dto.Thread]	"Bad Request"
//	@Failure		500			{object}	api.Response[[]dto.Thread]	"Internal Server Error"
//	@Router			/thread [get]
func (t *threadController) List(e echo.Context) error {
	return api.Execute(e, t.threadService.List)
}

// Create godoc
//
//	@Summary		Create thread
//	@Description	Create thread
//	@Tags			Thread
//	@Accept			json
//	@Produce		json
//	@Param			body	body		dto.CreateThread			true	"Create thread"
//	@Success		200		{object}	api.Response[dto.Thread]	"Success"
//	@Failure		400		{object}	api.Response[dto.Thread]	"Bad Request"
//	@Failure		500		{object}	api.Response[dto.Thread]	"Internal Server Error"
//	@Router			/thread [post]
func (t *threadController) Create(e echo.Context) error {
	return api.Execute(e, t.threadService.Create)
}
