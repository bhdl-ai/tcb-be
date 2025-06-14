package service

import (
	"context"
	"log/slog"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/logic/query/preload"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/repository"
)

type CustomerService interface {
	List(ctx context.Context, req dto.ListCustomer) (api.IResponse, error)
	Recommend(ctx context.Context, req dto.RecommendProduct) (api.IResponse, error)
}

type customerService struct {
	customerRepo                  repository.CustomerRepository
	customerProductLikelihoodRepo repository.CustomerProductLikelihoodRepository
}

func NewCustomerService(di do.Injector) (CustomerService, error) {
	return &customerService{
		customerRepo:                  do.MustInvoke[repository.CustomerRepository](di),
		customerProductLikelihoodRepo: do.MustInvoke[repository.CustomerProductLikelihoodRepository](di),
	}, nil
}

func (c *customerService) List(ctx context.Context, req dto.ListCustomer) (api.IResponse, error) {
	q := req.Query()
	p := &req.Page
	customers, err := c.customerRepo.FindMany(ctx, q, p,
		preload.InnerJoin("INNER JOIN customer_product_likelihood ON customer_product_likelihood.user_id = customers.user_id"),
	)
	if err != nil {
		slog.ErrorContext(ctx, "error when call customerRepo.FindMany", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(customers, mapper.Customer.ToDTO)).WithPagination(p).WithMessage("ok"), nil
}

func (c *customerService) Recommend(ctx context.Context, req dto.RecommendProduct) (api.IResponse, error) {
	p := &req.Page
	innerQ := req.InnerQuery()
	outerQ := req.OuterQuery()
	products, err := c.customerProductLikelihoodRepo.ListMostLikelihood(ctx, innerQ, outerQ, p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call Recommend", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(products, mapper.CustomerProductLikelihood.ToDTO)).WithPagination(p).WithMessage("ok"), nil
}
