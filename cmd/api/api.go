package api

import (
	"context"
	"log/slog"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/samber/do/v2"
	slogecho "github.com/samber/slog-echo"
	"github.com/spf13/cobra"

	"tcb-be/cmd/api/controller"
	"tcb-be/pkg/adapter"
	"tcb-be/pkg/common/api"
	"tcb-be/pkg/config"
	"tcb-be/pkg/connection"
	"tcb-be/pkg/repository"
	"tcb-be/pkg/service"
)

var Cmd = &cobra.Command{
	Use: "api",
	Run: func(cmd *cobra.Command, args []string) {
		if err := runAPI(cmd.Context()); err != nil {
			panic(err)
		}
	},
}

// @title			TCB Backend API
// @version		1.0
// @description	TCB BE API
// @basePath		/api
func runAPI(ctx context.Context) error {
	di := do.New()
	config.Inject(di)
	connection.Inject(di)
	adapter.Inject(di)
	repository.Inject(di)
	service.Inject(di)

	e := echo.New()
	e.Validator = api.Validator()

	//e.Use(middleware.CORS())
	e.Use(middleware.Recover())
	e.Use(slogecho.New(slog.Default()))

	route := e.Group("/api")

	// Register controllers
	controllers := []api.Controller{
		controller.NewProductController(di),
		controller.NewStorageController(di),
		controller.NewSwaggerController(di),
		controller.NewHealthController(di),
		controller.NewAIController(di),
		controller.NewChartController(di),
		controller.NewThreadController(di),
		controller.NewCustomerController(di),
		controller.NewSchemaExtractController(di),
		controller.NewCategoryController(di),
	}
	for _, c := range controllers {
		c.Register(route)
	}

	return e.Start(":8080")
}
