package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type CategoryScoreBoostRepository interface {
	IRepository[*model.CategoryScoreBoost]
}

type categoryScoreBoostRepository struct {
	Repository[*model.CategoryScoreBoost]
}

func NewCategoryScoreBoostRepository(di do.Injector) (CategoryScoreBoostRepository, error) {
	repo, err := NewRepository[*model.CategoryScoreBoost](di)
	if err != nil {
		return nil, err
	}
	return &categoryScoreBoostRepository{repo}, nil
}
