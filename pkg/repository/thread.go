package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type ThreadRepository interface {
	IRepository[*model.Thread]
}

type threadRepository struct {
	Repository[*model.Thread]
}

func NewThreadRepository(di do.Injector) (ThreadRepository, error) {
	repo, err := NewRepository[*model.Thread](di)
	if err != nil {
		return nil, err
	}
	return &threadRepository{repo}, nil
}
