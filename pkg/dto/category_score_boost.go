package dto

import (
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
)

type CategoryScoreBoost struct {
	CreatedAt     int64   `json:"created_at"`
	UpdatedAt     int64   `json:"updated_at"`
	CategoryID    string  `json:"category_id"`
	Revenue       float64 `json:"revenue"`
	CrossSell     float64 `json:"cross_sell"`
	Priority      float64 `json:"priority"`
	HistoricalCVR float64 `json:"historical_cvr"`
	Risk          float64 `json:"risk"`
	Quota         float64 `json:"quota"`
}

type ListCategoryScoreBoost struct {
	pagination.Page
	CategoryID string `query:"category_id"`
}

func (l ListCategoryScoreBoost) Query() query.Applier {
	return query.Like("category_id", l.CategoryID)
}

type EditCategoryScoreBoost struct {
	CategoryID    string  `param:"category_id" validate:"required" json:"-"`
	Revenue       float64 `json:"revenue"`
	CrossSell     float64 `json:"cross_sell"`
	Priority      float64 `json:"priority"`
	HistoricalCVR float64 `json:"historical_cvr"`
	Risk          float64 `json:"risk"`
	Quota         float64 `json:"quota"`
}
