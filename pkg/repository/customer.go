package repository

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/model"
)

type CustomerRepository interface {
	IRepository[*model.Customer]
}

type customerRepository struct {
	Repository[*model.Customer]
}

func NewCustomerRepository(di do.Injector) (CustomerRepository, error) {
	repo, err := NewRepository[*model.Customer](di)
	if err != nil {
		return nil, err
	}
	return &customerRepository{repo}, nil
}
