package repository

import (
	"context"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
	"tcb-be/pkg/model"
)

type CustomerProductLikelihoodRepository interface {
	IRepository[*model.CustomerProductLikelihood]
	ListMostLikelihood(ctx context.Context, innerQ query.Applier, outerQ query.Applier, p *pagination.Page) ([]*model.CustomerProductLikelihood, error)
}

type customerProductLikelihoodRepository struct {
	Repository[*model.CustomerProductLikelihood]
}

func NewCustomerProductLikelihoodRepository(di do.Injector) (CustomerProductLikelihoodRepository, error) {
	repo, err := NewRepository[*model.CustomerProductLikelihood](di)
	if err != nil {
		return nil, err
	}
	return &customerProductLikelihoodRepository{repo}, nil
}

func (r *customerProductLikelihoodRepository) ListMostLikelihood(ctx context.Context, innerQ query.Applier, outerQ query.Applier, p *pagination.Page) ([]*model.CustomerProductLikelihood, error) {
	p.Correct()
	innerDB := r.DB(ctx).Model(model.CustomerProductLikelihood{}).Select("DISTINCT ON (product_id) *").Order("product_id, created_at DESC")
	innerDB = innerQ.ApplyQuery(innerDB)
	var cnt int64
	if err := r.DB(ctx).Table("(?) AS s", innerDB).Count(&cnt).Error; err != nil {
		return nil, err
	}
	p.SetTotal(cnt)
	outerDB := r.DB(ctx).Table("(?) AS s", innerDB).Preload("Product")
	outerDB = outerQ.ApplyQuery(outerDB)
	outerDB = p.Apply(outerDB)
	var res []*model.CustomerProductLikelihood
	if err := outerDB.Find(&res).Error; err != nil {
		return nil, err
	}
	return res, nil
}
