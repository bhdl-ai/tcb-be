package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type MerchantRepository interface {
	IRepository[*model.Merchant]
}

type merchantRepository struct {
	Repository[*model.Merchant]
}

func NewMerchantRepository(di do.Injector) (MerchantRepository, error) {
	repo, err := NewRepository[*model.Merchant](di)
	if err != nil {
		return nil, err
	}
	return &merchantRepository{repo}, nil
}
