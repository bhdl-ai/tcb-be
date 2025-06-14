package service

import "github.com/samber/do/v2"

func Inject(di do.Injector) {
	do.Provide(di, NewStorageService)
	do.Provide(di, NewProductService)
	do.Provide(di, NewAIService)
	do.Provide(di, NewChartService)
	do.Provide(di, NewThreadService)
	do.Provide(di, NewCustomerService)
	do.Provide(di, NewSchemaExtractService)
	do.Provide(di, NewCategoryService)
}
