package config

import "github.com/samber/do/v2"

func Inject(di do.Injector) {
	do.Provide(di, NewConfig[Postgres])
	do.Provide(di, NewConfig[Storage])
}
