package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type CustomerProductLikelinessRepository interface {
	IRepository[*model.CustomerProductLikelihood]
}

type customerProductLikelinessRepository struct {
	Repository[*model.CustomerProductLikelihood]
}

func NewCustomerProductLikelinessRepository(di do.Injector) (CustomerProductLikelinessRepository, error) {
	repo, err := NewRepository[*model.CustomerProductLikelihood](di)
	if err != nil {
		return nil, err
	}
	return &customerProductLikelinessRepository{repo}, nil
}
