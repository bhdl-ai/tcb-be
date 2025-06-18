package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

type categoryScoreBoost struct{}

var CategoryScoreBoost = &categoryScoreBoost{}

func (categoryScoreBoost) ToDTO(m *model.CategoryScoreBoost) *dto.CategoryScoreBoost {
	if m == nil {
		return nil
	}
	return &dto.CategoryScoreBoost{
		CreatedAt:     m.CreatedAt.Unix(),
		UpdatedAt:     m.UpdatedAt.Unix(),
		CategoryID:    m.CategoryID,
		Revenue:       m.Revenue,
		CrossSell:     m.CrossSell,
		Priority:      m.Priority,
		HistoricalCVR: m.HistoricalCVR,
		Risk:          m.Risk,
		Quota:         m.Quota,
	}
}
