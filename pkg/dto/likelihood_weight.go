package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type LikelihoodWeight struct {
	Field  string  `json:"field"`
	Weight float64 `json:"weight"`
}

type ListLikelihoodWeight struct {
	pagination.Page
	Field string `query:"field"`
}

func (l ListLikelihoodWeight) Query() query.Applier {
	return query.Like("field", l.Field)
}

type EditLikelihoodWeight struct {
	Field  string  `param:"field" validate:"required" json:"-"`
	Weight float64 `json:"weight" validate:"required"`
}
