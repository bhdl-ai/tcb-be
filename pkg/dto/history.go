package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type History struct {
	ID        uint   `json:"id"`
	CreatedAt int64  `json:"created_at"`
	Sender    string `json:"sender"`
	ThreadID  string `json:"thread_id"`
	Type      string `json:"type" validate:"required"`
	Content   string `json:"content" validate:"required"`
	Data      any    `json:"data,omitempty"` // Use any for flexible data types
}

type ListHistory struct {
	pagination.Page
	ThreadID string `param:"thread_id" validate:"required"`
}

func (l ListHistory) Query() query.Applier {
	return query.And(
		query.Equal("thread_id", l.ThreadID),
	)
}
