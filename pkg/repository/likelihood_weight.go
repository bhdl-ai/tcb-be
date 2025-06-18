package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type LikelihoodWeightRepository interface {
	IRepository[*model.LikelihoodWeight]
}

type likelihoodWeightRepository struct {
	Repository[*model.LikelihoodWeight]
}

func NewLikelihoodWeightRepository(di do.Injector) (LikelihoodWeightRepository, error) {
	repo, err := NewRepository[*model.LikelihoodWeight](di)
	if err != nil {
		return nil, err
	}
	return &likelihoodWeightRepository{repo}, nil
}
