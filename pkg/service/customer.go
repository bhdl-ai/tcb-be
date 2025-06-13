package service

import (
	"context"
	"log/slog"

	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/repository"
)

type CustomerService interface {
	List(ctx context.Context, req dto.ListCustomer) (api.IResponse, error)
}

type customerService struct {
	customerRepo repository.CustomerRepository
}

func NewCustomerService(di do.Injector) (CustomerService, error) {
	return &customerService{
		customerRepo: do.MustInvoke[repository.CustomerRepository](di),
	}, nil
}

func (c *customerService) List(ctx context.Context, req dto.ListCustomer) (api.IResponse, error) {
	q := req.Query()
	p := &req.Page
	customers, err := c.customerRepo.FindMany(ctx, q, p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call customerRepo.FindMany", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(customers, mapper.Customer.ToDTO)).WithPagination(p).WithMessage("ok"), nil
}
