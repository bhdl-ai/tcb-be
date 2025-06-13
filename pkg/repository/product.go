package repository

import (
	"context"

	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type ProductRepository interface {
	IRepository[*model.Product]
	ListCategory(ctx context.Context) ([]string, error)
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

func (p *productRepository) ListCategory(ctx context.Context) ([]string, error) {
	var categories []string
	if err := p.DB(ctx).Model(&model.Product{}).Distinct().Pluck("category", &categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}
