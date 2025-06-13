package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

type threadMapper struct{}

var Thread threadMapper

func (threadMapper) ToDTO(m *model.Thread) *dto.Thread {
	if m == nil {
		return nil
	}
	return &dto.Thread{
		ID:       m.ID,
		ThreadID: m.ThreadID,
		Name:     m.Name,
		Category: m.Category,
	}
}
