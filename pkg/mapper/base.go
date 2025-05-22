package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

func BaseToDTO(m model.Model) dto.DTO {
	return dto.DTO{
		ID:        m.ID,
		CreatedAt: m.CreatedAt.Unix(),
		CreatedBy: m.CreatedBy,
		UpdatedAt: m.UpdatedAt.Unix(),
		UpdatedBy: m.UpdatedBy,
	}
}
