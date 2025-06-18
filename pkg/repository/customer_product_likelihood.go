package repository

import (
	"context"
	"time"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
	"tcb-be/pkg/common/memcache"
	"tcb-be/pkg/model"
)

type CustomerProductLikelihoodRepository interface {
	IRepository[*model.CustomerProductLikelihood]
	ListMostLikelihood(ctx context.Context, innerQ query.Applier, outerQ query.Applier, p *pagination.Page) ([]*model.CustomerProductLikelihood, error)
}

type customerProductLikelihoodRepository struct {
	Repository[*model.CustomerProductLikelihood]
	normCache   memcache.Cache[*model.CategoryScoreBoostNorm]
	weightCache memcache.Cache[map[string]float64]
}

func NewCustomerProductLikelihoodRepository(di do.Injector) (CustomerProductLikelihoodRepository, error) {
	repo, err := NewRepository[*model.CustomerProductLikelihood](di)
	if err != nil {
		return nil, err
	}
	return &customerProductLikelihoodRepository{
		Repository:  repo,
		normCache:   memcache.New[*model.CategoryScoreBoostNorm](time.Minute * 5),
		weightCache: memcache.New[map[string]float64](time.Minute * 5),
	}, nil
}

func (r *customerProductLikelihoodRepository) getBoostNorm(ctx context.Context) (*model.CategoryScoreBoostNorm, map[string]float64, error) {
	norm, err := r.normCache.GetOrCreate("data", func() (*model.CategoryScoreBoostNorm, error) {
		var res *model.CategoryScoreBoostNorm
		if err := r.DB(ctx).
			Model(model.CategoryScoreBoost{}).
			Select(`min(revenue)        min_revenue,
       max(revenue)        max_revenue,
       min(cross_sell)     min_cross_sell,
       max(cross_sell)     max_cross_sell,
       min(priority)       min_priority,
       max(priority)       max_priority,
       min(historical_cvr) min_historical_cvr,
       max(historical_cvr) max_historical_cvr,
       min(risk)           min_risk,
       max(risk)           max_risk,
       min(quota)          min_quota,
       max(quota)          max_quota`).
			Find(&res).Error; err != nil {
			return nil, err
		}
		return res, nil
	})
	if err != nil {
		return nil, nil, err
	}
	weight, err := r.weightCache.GetOrCreate("weight", func() (map[string]float64, error) {
		var res []*model.LikelihoodWeight
		if err := r.DB(ctx).Model(model.LikelihoodWeight{}).Find(&res).Error; err != nil {
			return nil, err
		}
		weightMap := make(map[string]float64, len(res))
		for _, w := range res {
			weightMap[w.Field] = w.Weight
		}
		return weightMap, nil
	})
	if err != nil {
		return nil, nil, err
	}
	return norm, weight, nil
}

func (r *customerProductLikelihoodRepository) ListMostLikelihood(ctx context.Context, innerQ query.Applier, outerQ query.Applier, p *pagination.Page) ([]*model.CustomerProductLikelihood, error) {
	norm, weight, err := r.getBoostNorm(ctx)
	if err != nil {
		return nil, err
	}
	p.Correct()
	innerDB := r.DB(ctx).Model(model.CustomerProductLikelihood{}).
		Select(
			"DISTINCT ON (customer_product_likelihood.product_id) *, "+
				"customer_product_likelihood.likelihood*? + "+
				"?*(csb.revenue - ?)/? + "+
				"?*(csb.cross_sell -?)/? + "+
				"?*(csb.priority -?)/? + "+
				"?*(csb.historical_cvr -?)/? + "+
				"?*(csb.risk -?)/? + "+
				"?*(csb.quota -?)/?"+
				" boosted_likelihood",
			weight["likelihood"],
			weight["revenue"], norm.MinRevenue, norm.MaxRevenue-norm.MinRevenue,
			weight["cross_sell"], norm.MinCrossSell, norm.MaxCrossSell-norm.MinCrossSell,
			weight["priority"], norm.MinPriority, norm.MaxPriority-norm.MinPriority,
			weight["historical_cvr"], norm.MinHistoricalCVR, norm.MaxHistoricalCVR-norm.MinHistoricalCVR,
			weight["risk"], norm.MinRisk, norm.MaxRisk-norm.MinRisk,
			weight["quota"], norm.MinQuota, norm.MaxQuota-norm.MinQuota,
		).
		InnerJoins("INNER JOIN products p ON p.product_id = customer_product_likelihood.product_id").
		InnerJoins("INNER JOIN categories c ON c.category_id = p.category").
		InnerJoins("INNER JOIN category_score_boosts csb ON csb.category_id = c.category_id").
		Order("customer_product_likelihood.product_id, customer_product_likelihood.created_at DESC")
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
