package service

import (
	"context"
	"github.com/samber/do/v2"
	"log/slog"
	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/repository"
)

type CategoryService interface {
	List(ctx context.Context, req dto.ListCategory) (api.IResponse, error)
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(di do.Injector) (CategoryService, error) {
	return &categoryService{
		categoryRepo: do.MustInvoke[repository.CategoryRepository](di),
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
