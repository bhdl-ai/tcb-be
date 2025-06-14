package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type HistoryRepository interface {
	IRepository[*model.History]
}

type historyRepository struct {
	Repository[*model.History]
}

func NewHistoryRepository(di do.Injector) (HistoryRepository, error) {
	repo, err := NewRepository[*model.History](di)
	if err != nil {
		return nil, err
	}
	return &historyRepository{repo}, nil
}
