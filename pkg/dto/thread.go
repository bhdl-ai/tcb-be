package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type Thread struct {
	ID       uint   `json:"id"`
	ThreadID string `json:"thread_id"`
	Name     string `json:"name"`
	Category string `json:"category"`
}

type ListThread struct {
	pagination.Page
	TheadID  string `query:"thread_id"`
	Name     string `query:"name"`
	Category string `query:"category"`
}

func (req ListThread) Query() query.Applier {
	return query.And(
		query.NonZero(req.TheadID,
			query.Equal("thread_id", req.TheadID),
		),
		query.NonZero(req.Name,
			query.Like("name", req.Name),
		),
		query.NonZero(req.Category,
			query.Equal("category", req.Category),
		),
	)
}

type CreateThread struct {
	Name     string `json:"name" validate:"required"`
	Category string `json:"category" validate:"required"`
}
