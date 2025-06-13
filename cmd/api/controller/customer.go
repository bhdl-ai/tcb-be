package controller

import (
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/service"
)

type customerController struct {
	api.Controller
	customerService service.CustomerService
}

func NewCustomerController(di do.Injector) api.Controller {
	return &customerController{
		customerService: do.MustInvoke[service.CustomerService](di),
	}
}

func (c *customerController) Register(g *echo.Group) {
	g = g.Group("/customer")
	g.GET("", c.List)
}

// List godoc
//
//	@Summary		List Customers
//	@Description	List all customers
//	@ID				list-customers
//	@Tags			Customer
//	@Accept			json
//	@Produce		json
//	@Param			page		query		int								false	"Page number (default 1)"
//	@Param			pageSize	query		int								false	"Number of items per page (default 10)"
//	@Param			customer_id	query		string							false	"Customer ID to filter by"
//	@Success		200			{object}	api.Response[[]dto.Customer]	"Success Response"
//	@Failure		400			{object}	api.Response[string]			"Bad Request"
//	@Failure		500			{object}	api.Response[string]			"Internal Server Error"
//	@Router			/customer [get]
func (c *customerController) List(e echo.Context) error {
	return api.Execute(e, c.customerService.List)
}
