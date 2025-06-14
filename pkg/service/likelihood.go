package service

import (
	"github.com/samber/do/v2"

	"tcb-be/pkg/repository"
)

type LikelihoodService interface {
}

type likelihoodService struct {
	likelihoodRepo repository.CustomerProductLikelihoodRepository
}

func NewLikelihoodService(di do.Injector) (LikelihoodService, error) {
	return &likelihoodService{
		likelihoodRepo: do.MustInvoke[repository.CustomerProductLikelihoodRepository](di),
	}, nil
}
