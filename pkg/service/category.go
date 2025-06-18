package service

import (
	"context"
	"log/slog"

	"github.com/samber/do/v2"
	"gorm.io/gorm"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/model"
	"tcb-be/pkg/repository"
)

type CategoryService interface {
	List(ctx context.Context, req dto.ListCategory) (api.IResponse, error)
	ListScoreBoost(ctx context.Context, req dto.ListCategoryScoreBoost) (api.IResponse, error)
	EditScoreBoost(ctx context.Context, req dto.EditCategoryScoreBoost) (api.IResponse, error)
	ListLikelihoodWeights(ctx context.Context, req dto.ListLikelihoodWeight) (api.IResponse, error)
	EditLikelihoodWeight(ctx context.Context, req dto.EditLikelihoodWeight) (api.IResponse, error)
}

type categoryService struct {
	categoryRepo           repository.CategoryRepository
	categoryScoreBoostRepo repository.CategoryScoreBoostRepository
	likelihoodWeightRepo   repository.LikelihoodWeightRepository
}

func NewCategoryService(di do.Injector) (CategoryService, error) {
	return &categoryService{
		categoryRepo:           do.MustInvoke[repository.CategoryRepository](di),
		categoryScoreBoostRepo: do.MustInvoke[repository.CategoryScoreBoostRepository](di),
		likelihoodWeightRepo:   do.MustInvoke[repository.LikelihoodWeightRepository](di),
	}, nil
}

func (c *categoryService) List(ctx context.Context, req dto.ListCategory) (api.IResponse, error) {
	q := req.Query()
	p := &req.Page
	categories, err := c.categoryRepo.FindMany(ctx, q, p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call categoryRepo.FindMany", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(categories, mapper.Category.ToDTO)).WithMessage("ok").WithPagination(p), nil
}

func (c *categoryService) ListLikelihoodWeights(ctx context.Context, req dto.ListLikelihoodWeight) (api.IResponse, error) {
	q := req.Query()
	p := &req.Page
	weights, err := c.likelihoodWeightRepo.FindMany(ctx, q, p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call likelihoodWeightRepo.FindMany", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(weights, mapper.LikelihoodWeight.ToDTO)).WithMessage("ok").WithPagination(p), nil
}

func (c *categoryService) EditLikelihoodWeight(ctx context.Context, req dto.EditLikelihoodWeight) (api.IResponse, error) {
	w, err := c.likelihoodWeightRepo.FindFirst(ctx, query.Equal("field", req.Field))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.BadRequest("weight not found for field: %s", req.Field)
		}
		slog.ErrorContext(ctx, "error when call likelihoodWeightRepo.FindFirst", "error", err, "req", req)
		return nil, err
	}
	w.Weight = req.Weight
	if err := c.likelihoodWeightRepo.Save(ctx, w); err != nil {
		slog.ErrorContext(ctx, "error when call likelihoodWeightRepo.Save", "error", err, "req", req)
		return nil, err
	}
	return api.Success(mapper.LikelihoodWeight.ToDTO(w)).WithMessage("ok"), nil
}

func (c *categoryService) ListScoreBoost(ctx context.Context, req dto.ListCategoryScoreBoost) (api.IResponse, error) {
	q := req.Query()
	p := &req.Page
	scoreBoosts, err := c.categoryScoreBoostRepo.FindMany(ctx, q, p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call categoryScoreBoostRepo.FindMany", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(scoreBoosts, mapper.CategoryScoreBoost.ToDTO)).WithMessage("ok").WithPagination(p), nil
}

func (c *categoryService) EditScoreBoost(ctx context.Context, req dto.EditCategoryScoreBoost) (api.IResponse, error) {
	sb, err := c.categoryScoreBoostRepo.FindFirst(ctx, query.Equal("category_id", req.CategoryID))
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		slog.ErrorContext(ctx, "error when call categoryScoreBoostRepo.FindByCategoryID", "error", err, "req", req)
		return nil, err
	}

	if sb == nil {
		sb = &model.CategoryScoreBoost{
			CategoryID: req.CategoryID,
		}
	}
	sb.Revenue = req.Revenue
	sb.CrossSell = req.CrossSell
	sb.Priority = req.Priority
	sb.HistoricalCVR = req.HistoricalCVR
	sb.Risk = req.Risk
	sb.Quota = req.Quota

	if err := c.categoryScoreBoostRepo.Save(ctx, sb); err != nil {
		slog.ErrorContext(ctx, "error when call categoryScoreBoostRepo.Save", "error", err, "req", req)
		return nil, err
	}

	return api.Success(mapper.CategoryScoreBoost.ToDTO(sb)).WithMessage("ok"), nil
}
