package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type FileRepository interface {
	IRepository[*model.File]
}

type fileRepository struct {
	Repository[*model.File]
}

func NewFileRepository(di do.Injector) (FileRepository, error) {
	repo, err := NewRepository[*model.File](di)
	if err != nil {
		return nil, err
	}
	return &fileRepository{repo}, nil
}
