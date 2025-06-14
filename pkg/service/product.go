package service

import (
	"context"
	"log/slog"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/repository"
)

type ProductService interface {
	List(ctx context.Context, req dto.ListProduct) (api.IResponse, error)
	ListCategory(ctx context.Context, req dto.ListCategory) (api.IResponse, error)
}

type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(di do.Injector) (ProductService, error) {
	return &productService{
		productRepo: do.MustInvoke[repository.ProductRepository](di),
	}, nil
}

func (s *productService) List(ctx context.Context, req dto.ListProduct) (api.IResponse, error) {
	p := &req.Page
	q := req.Query()
	products, err := s.productRepo.FindMany(ctx, q, p)
	if err != nil {
		return nil, err
	}
	return api.Success(tlf.Map(products, mapper.ProductToDTO)).WithPagination(p).WithMessage("success"), nil
}

func (s *productService) ListCategory(ctx context.Context, req dto.ListCategory) (api.IResponse, error) {
	q := req.Query()
	p := &req.Page
	c, err := s.productRepo.ListCategory(ctx, q, p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call ListCategory", "error", err)
		return nil, err
	}
	return api.Success(c).WithPagination(p).WithMessage("ok"), nil
}
