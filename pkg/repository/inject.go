package repository

import "github.com/samber/do/v2"

func Inject(di do.Injector) {
	do.Provide(di, NewFileRepository)
	do.Provide(di, NewProductRepository)
	do.Provide(di, NewUserFeatureSnapshotRepository)
	do.Provide(di, NewThreadRepository)
	do.Provide(di, NewCustomerRepository)
	do.Provide(di, NewCustomerProductLikelihoodRepository)
	do.Provide(di, NewCategoryRepository)
	do.Provide(di, NewHistoryRepository)
	do.Provide(di, NewCategoryScoreBoostRepository)
	do.Provide(di, NewLikelihoodWeightRepository)
}
