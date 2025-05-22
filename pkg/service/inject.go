package service

import "github.com/samber/do/v2"

func Inject(di do.Injector) {
	do.Provide(di, NewMerchantService)
	do.Provide(di, NewStorageService)
}
