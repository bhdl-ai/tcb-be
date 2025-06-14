package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

type categoryMapper struct{}

var Category categoryMapper

func (categoryMapper) ToDTO(m *model.Category) *dto.Category {
	if m == nil {
		return nil
	}
	return &dto.Category{
		CategoryId:   m.CategoryId,
		Name:         m.Name,
		Description:  m.Description,
		UserPortrait: m.UserPortrait,
	}
}
