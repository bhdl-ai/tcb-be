package repository

import (
	"github.com/samber/do/v2"
	"tcb-be/pkg/model"
)

type CategoryRepository interface {
	IRepository[*model.Category]
}

type categoryRepository struct {
	Repository[*model.Category]
}

func NewCategoryRepository(di do.Injector) (CategoryRepository, error) {
	repo, err := NewRepository[*model.Category](di)
	if err != nil {
		return nil, err
	}
	return &categoryRepository{repo}, nil
}
