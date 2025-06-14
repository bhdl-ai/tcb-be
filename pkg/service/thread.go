package service

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"github.com/samber/do/v2"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/model"
	"tcb-be/pkg/repository"
)

type ThreadService interface {
	List(ctx context.Context, req dto.ListThread) (api.IResponse, error)
	Create(ctx context.Context, req dto.CreateThread) (api.IResponse, error)
	History(ctx context.Context, req dto.ListHistory) (api.IResponse, error)
}

type threadService struct {
	threadRepo  repository.ThreadRepository
	historyRepo repository.HistoryRepository
}

func NewThreadService(di do.Injector) (ThreadService, error) {
	return &threadService{
		threadRepo:  do.MustInvoke[repository.ThreadRepository](di),
		historyRepo: do.MustInvoke[repository.HistoryRepository](di),
	}, nil
}

func (s *threadService) History(ctx context.Context, req dto.ListHistory) (api.IResponse, error) {
	q := req.Query()
	p := &req.Page
	p.Order = "-id"
	histories, err := s.historyRepo.FindMany(ctx, q, p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call historyRepo.FindMany", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(histories, mapper.History.ToDTO)).WithPagination(p).WithMessage("ok"), nil
}

func (s *threadService) List(ctx context.Context, req dto.ListThread) (api.IResponse, error) {
	q := req.Query()
	p := req.Page
	threads, err := s.threadRepo.FindMany(ctx, q, &p)
	if err != nil {
		slog.ErrorContext(ctx, "error when call threadRepo.FindMany", "error", err, "req", req)
		return nil, err
	}
	return api.Success(tlf.Map(threads, mapper.Thread.ToDTO)).WithPagination(&p).WithMessage("ok"), nil
}

func (s *threadService) Create(ctx context.Context, req dto.CreateThread) (api.IResponse, error) {
	thread := &model.Thread{
		ThreadID: uuid.NewString(),
		Name:     req.Name,
		Category: req.Category,
	}
	if err := s.threadRepo.Create(ctx, thread); err != nil {
		slog.ErrorContext(ctx, "error when call threadRepo.Create", "error", err, "req", req)
		return nil, err
	}
	return api.Success(mapper.Thread.ToDTO(thread)).WithMessage("ok"), nil
}
