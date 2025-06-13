package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type ProductRepository interface {
	IRepository[*model.Product]
}

type productRepository struct {
	Repository[*model.Product]
}

func NewProductRepository(di do.Injector) (ProductRepository, error) {
	repo, err := NewRepository[*model.Product](di)
	if err != nil {
		return nil, err
	}
	return &productRepository{repo}, nil
}
