package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

type likelihoodWeightMapper struct {
}

var LikelihoodWeight likelihoodWeightMapper

func (l *likelihoodWeightMapper) ToDTO(m *model.LikelihoodWeight) *dto.LikelihoodWeight {
	if m == nil {
		return nil
	}
	return &dto.LikelihoodWeight{
		Field:  m.Field,
		Weight: m.Weight,
	}
}
