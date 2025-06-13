package service

import (
	"context"
	"strings"

	"github.com/samber/do/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/dto"
)

type SchemaExtractService interface {
	Extract(ctx context.Context, req dto.ExtractSchema) (api.IResponse, error)
}

type schemaExtractService struct {
}

func NewSchemaExtractService(di do.Injector) (SchemaExtractService, error) {
	return &schemaExtractService{}, nil
}

func getDBType(dsn string) (string, error) {
	parts := strings.Split(dsn, "://")
	if len(parts) < 2 {
		return "", errors.BadRequest("invalid dsn format")
	}
	return parts[0], nil
}

func (s *schemaExtractService) Extract(ctx context.Context, req dto.ExtractSchema) (api.IResponse, error) {
	dbType, err := getDBType(req.DSN)
	if err != nil {
		return nil, err
	}
	switch dbType {
	case "mysql":
	case "postgresql":
		res, err := extractPostgres(ctx, req)
		if err != nil {
			return nil, err
		}
		return api.Success(res).WithMessage("success"), nil

	}
	return nil, errors.BadRequest("unsupported database type: %s", dbType)
}

func extractPostgres(ctx context.Context, req dto.ExtractSchema) (any, error) {
	db, err := gorm.Open(postgres.Open(req.DSN), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	tableNames := make([]string, 0)
	if err := db.Table("information_schema.tables").
		Where("table_catalog = ?", req.DatabaseName).
		Where("table_type = ?", "BASE TABLE").
		Where("table_schema = ?", req.Schema).Pluck("table_name", &tableNames).Error; err != nil {
		return nil, err
	}
	var cols []dto.DBCol
	if err := db.Table("information_schema.columns").
		Where("table_schema = ?", req.Schema).
		Where("table_name IN ?", tableNames).Find(&cols).Error; err != nil {
		return nil, err
	}
	res := dto.Schema{
		Name:       req.DatabaseName,
		TableNames: tableNames,
		Tables:     make(map[string]*dto.SchemaTable),
	}
	for _, col := range cols {
		if _, ok := res.Tables[col.TableName]; !ok {
			res.Tables[col.TableName] = &dto.SchemaTable{
				Name:    col.TableName,
				Columns: []dto.DBCol{},
			}
		}
		res.Tables[col.TableName].Columns = append(res.Tables[col.TableName].Columns, col)
	}

	return res, nil
}
