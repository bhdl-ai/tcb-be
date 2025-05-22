package service

import (
	"context"
	"github.com/samber/do/v2"
	"log/slog"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/model"
	"tcb-be/pkg/repository"
)

type MerchantService interface {
	List(ctx context.Context, req dto.ListMerchant) (api.IResponse, error)
	Create(ctx context.Context, req dto.CreateMerchant) (api.IResponse, error)
}

type merchantService struct {
	merchantRepo repository.MerchantRepository
}

func NewMerchantService(di do.Injector) (MerchantService, error) {
	return &merchantService{
		merchantRepo: do.MustInvoke[repository.MerchantRepository](di),
	}, nil
}

func (m *merchantService) List(ctx context.Context, req dto.ListMerchant) (api.IResponse, error) {
	p := req.Page
	q := req.Query()
	merchants, err := m.merchantRepo.FindMany(ctx, q, &p)
	if err != nil {
		return nil, err
	}
	return api.Success(tlf.Map(merchants, mapper.MerchantToDTO)).WithPagination(&p), nil
}

func (m *merchantService) Create(ctx context.Context, req dto.CreateMerchant) (api.IResponse, error) {
	cnt, err := m.merchantRepo.Count(ctx, query.Simple().Equal("code", req.Code))
	if err != nil {
		slog.ErrorContext(ctx, "error when call merchantRepo.Count", "error", err, "code", req.Code)
		return nil, err
	}
	if cnt != 0 {
		return nil, errors.BadRequest("merchant already exists")
	}
	merchant := &model.Merchant{
		Code: req.Code,
	}
	if err := m.merchantRepo.Create(ctx, merchant); err != nil {
		slog.ErrorContext(ctx, "error when call merchantRepo.Create", "error", err, "merchant", merchant)
		return nil, err
	}
	return api.Success(mapper.MerchantToDTO(merchant)), nil
}
