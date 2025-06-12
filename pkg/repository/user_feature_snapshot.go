package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type UserFeatureSnapshotRepository interface {
	IRepository[*model.UserFeatureSnapshot]
}

type userFeatureSnapshotRepository struct {
	Repository[*model.UserFeatureSnapshot]
}

func NewUserFeatureSnapshotRepository(di do.Injector) (UserFeatureSnapshotRepository, error) {
	repo, err := NewRepository[*model.UserFeatureSnapshot](di)
	if err != nil {
		return nil, err
	}
	return &userFeatureSnapshotRepository{
		Repository: repo,
	}, nil
}
