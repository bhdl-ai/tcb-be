package api

import (
	"context"
	"github.com/labstack/echo/v4"
	"github.com/samber/do/v2"
	"github.com/spf13/cobra"

	"tcb-be/cmd/api/controller"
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

func runAPI(ctx context.Context) error {
	di := do.New()
	config.Inject(di)
	connection.Inject(di)
	repository.Inject(di)
	service.Inject(di)

	e := echo.New()

	route := e.Group("/api")

	// Register controllers
	controllers := []api.Controller{
		controller.NewMerchantController(di),
	}
	for _, c := range controllers {
		c.Register(route)
	}

	return e.Start(":8080")
}
