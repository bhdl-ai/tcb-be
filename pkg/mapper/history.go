package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

type historyMapper struct{}

var History = &historyMapper{}

func (historyMapper) ToDTO(m *model.History) *dto.History {
	if m == nil {
		return nil
	}
	return &dto.History{
		ID:       m.ID,
		ThreadID: m.ThreadID,
		Type:     m.Type,
		Content:  m.Content,
		Data:     m.Data.Data,
	}
}
