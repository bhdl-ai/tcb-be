package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type Category struct {
	CategoryId   string `json:"category_id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	UserPortrait string `json:"user_portrait"`
}

type ListCategory struct {
	pagination.Page
	CategoryId string `query:"category_id"`
}

func (l ListCategory) Query() query.Applier {
	return query.NonZero(l.CategoryId, query.Like("category", l.CategoryId))
}
