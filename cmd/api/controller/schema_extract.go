package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type schemaExtractController struct {
	api.Controller
	schemaExtractService service.SchemaExtractService
}

func NewSchemaExtractController(di do.Injector) api.Controller {
	return &schemaExtractController{
		schemaExtractService: do.MustInvoke[service.SchemaExtractService](di),
	}
}

func (s *schemaExtractController) Register(g *echo.Group) {
	g = g.Group("/schema-extract")
	g.POST("", s.Extract)
}

// Extract godoc
//	@Summary		Extract schema from database
//	@Description	Extract schema from database
//	@Tags			Schema Extract
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.ExtractSchema			true	"Extract Schema Request"
//	@Success		200		{object}	api.Response[dto.Schema]	"Schema Extract Response"
//	@Failure		400		{object}	api.Response[dto.Schema]	"Bad Request"
//	@Failure		500		{object}	api.Response[dto.Schema]	"Internal Server Error"
//	@Router			/schema-extract [post]
func (s *schemaExtractController) Extract(c echo.Context) error {
	return api.Execute(c, s.schemaExtractService.Extract)
}
