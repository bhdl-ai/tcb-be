package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type CustomerProductLikelinessRepository interface {
	IRepository[*model.CustomerProductLikeliness]
}

type customerProductLikelinessRepository struct {
	Repository[*model.CustomerProductLikeliness]
}

func NewCustomerProductLikelinessRepository(di do.Injector) (CustomerProductLikelinessRepository, error) {
	repo, err := NewRepository[*model.CustomerProductLikeliness](di)
	if err != nil {
		return nil, err
	}
	return &customerProductLikelinessRepository{repo}, nil
}
