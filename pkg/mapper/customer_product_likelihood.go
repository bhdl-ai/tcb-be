package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

type customerProductLikelihood struct{}

var CustomerProductLikelihood customerProductLikelihood

func (customerProductLikelihood) ToDTO(m *model.CustomerProductLikelihood) *dto.CustomerProductLikelihood {
	return &dto.CustomerProductLikelihood{
		CreatedAt:         m.CreatedAt.Unix(),
		UserID:            m.UserID,
		CategoryID:        m.CategoryID,
		ProductID:         m.ProductID,
		Likelihood:        m.Likelihood,
		ModelID:           m.ModelID,
		Metadata:          m.Metadata.Data,
		BoostedLikelihood: m.BoostedLikelihood,
		Product:           ProductToDTO(m.Product),
	}
}
