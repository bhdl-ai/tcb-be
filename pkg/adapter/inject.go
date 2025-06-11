package adapter

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/adapter/ai"
)

func Inject(di do.Injector) {
	do.Provide(di, ai.NewAdapter)
}
