package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type chartController struct {
	api.Controller
	chartService service.ChartService
}

func NewChartController(di do.Injector) api.Controller {
	return &chartController{
		chartService: do.MustInvoke[service.ChartService](di),
	}
}

func (c *chartController) Register(g *echo.Group) {
	g = g.Group("/chart")
	g.GET("", c.List)
	g.POST("", c.GetChart)
}

func (c *chartController) List(e echo.Context) error {
	return api.ExecuteInfo(e, c.chartService.List)
}

// GetChart godoc
//
//	@Summary		Get chart by feature
//	@Description	Get chart by feature
//	@Tags			Chart
//	@Accept			json
//	@Produce		json
//	@Param			body	body		dto.GetCharts					true	"Get chart by feature"
//	@Success		200		{object}	api.Response[[]dto.ChartData]	"Success"
//	@Failure		400		{object}	api.Response[[]dto.ChartData]	"Bad Request"
//	@Failure		500		{object}	api.Response[[]dto.ChartData]	"Internal Server Error"
//	@Router			/chart [post]
func (c *chartController) GetChart(e echo.Context) error {
	return api.Execute(e, c.chartService.GetChart)
}
