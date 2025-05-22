package service

import (
	"context"
	"fmt"
	"github.com/samber/do/v2"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/utility/random"
	"tcb-be/pkg/config"
	"tcb-be/pkg/dto"
	"tcb-be/pkg/mapper"
	"tcb-be/pkg/model"
	"tcb-be/pkg/repository"
)

type StorageService interface {
	UploadFile(ctx context.Context, req dto.UploadFile) (api.IResponse, error)
}

type storageService struct {
	fileRepo      repository.FileRepository
	storageConfig config.Storage
}

func NewStorageService(di do.Injector) (StorageService, error) {
	return &storageService{
		fileRepo:      do.MustInvoke[repository.FileRepository](di),
		storageConfig: do.MustInvoke[config.Storage](di),
	}, nil
}

func randomizeName(name string) string {
	ext := filepath.Ext(name)
	name = strings.TrimSuffix(name, ext)
	return fmt.Sprintf("%v-%v%v", name, random.String(10, random.AlphabetL+random.Numeric), ext)
}

func (s *storageService) UploadFile(ctx context.Context, req dto.UploadFile) (api.IResponse, error) {
	file, err := req.File.Open()
	if err != nil {
		return nil, err
	}
	name := req.File.Filename
	name = filepath.Base(name)
	name = randomizeName(name)
	if err := os.MkdirAll(s.storageConfig.Path, os.ModePerm); err != nil {
		slog.ErrorContext(ctx, "error when call os.MkdirAll", "error", err, "path", s.storageConfig.Path)
		return nil, err
	}
	filePath := filepath.Join(s.storageConfig.Path, name)
	out, err := os.Create(filePath)
	if err != nil {
		slog.ErrorContext(ctx, "error when call os.Create", "error", err, "path", filePath)
		return nil, err
	}
	defer out.Close()
	if _, err := io.Copy(out, file); err != nil {
		slog.ErrorContext(ctx, "error when call io.Copy", "error", err, "path", filePath)
		return nil, err
	}
	m := &model.File{
		Name:        name,
		Description: req.Description,
		Path:        filePath,
	}
	if err := s.fileRepo.Create(ctx, m); err != nil {
		slog.ErrorContext(ctx, "error when fileRepo.Create", "error", err, "file", m)
		return nil, err
	}

	return api.Success(mapper.FileToDTO(m)).WithMessage("success"), nil
}
