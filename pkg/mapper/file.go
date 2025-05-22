package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

func FileToDTO(m *model.File) *dto.File {
	if m == nil {
		return nil
	}
	return &dto.File{
		DTO:         BaseToDTO(m.Model),
		Name:        m.Name,
		Description: m.Description,
		Path:        m.Path,
	}
}
