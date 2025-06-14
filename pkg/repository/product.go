package repository

import (
	"context"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
	"tcb-be/pkg/model"
)

type ProductRepository interface {
	IRepository[*model.Product]
	ListCategory(ctx context.Context, q query.Applier, p *pagination.Page) ([]string, error)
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

func (r *productRepository) ListCategory(ctx context.Context, q query.Applier, p *pagination.Page) ([]string, error) {
	db := r.DB(ctx).Model(model.Product{}).Distinct("category")
	p.Correct()
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, err
	}
	p.SetTotal(total)
	var categories []string
	db = p.Apply(db)
	db = q.ApplyQuery(db)
	if err := db.Pluck("category", &categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}
