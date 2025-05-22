package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type Merchant struct {
	DTO
	Code string `json:"code"`
}

type ListMerchant struct {
	pagination.Page
	Code string `query:"code"`
}

func (req ListMerchant) Query() query.Applier {
	return query.And(
		query.Like("code", req.Code),
	)
}

type CreateMerchant struct {
	Code string `json:"code" validate:"required"`
}
