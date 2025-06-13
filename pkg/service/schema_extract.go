package service

import (
	"context"

	"github.com/samber/do/v2"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/utility/tlf"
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

func (s *schemaExtractService) Extract(ctx context.Context, req dto.ExtractSchema) (api.IResponse, error) {
	res, err := extractDB(req)
	if err != nil {
		return nil, err
	}
	return api.Success(res).WithMessage("success"), nil
}

func extractDB(req dto.ExtractSchema) (*dto.Schema, error) {
	name := ""
	var dialect gorm.Dialector
	switch req.Type {
	case "mysql":
		name = req.Schema
		dialect = mysql.Open(req.DSN)
	case "postgresql", "pq":
		name = req.Catalog + "." + req.Schema
		dialect = postgres.Open(req.DSN)
	default:
		return nil, errors.BadRequest("unsupported(yet) database type: %s", req.Type)
	}
	db, err := gorm.Open(dialect, &gorm.Config{})
	if err != nil {
		return nil, err
	}
	db = db.Debug()
	q := query.Simple().Equal("table_schema", req.Schema).Equal("table_type", "BASE TABLE").Equal("table_catalog", req.Catalog)
	tableNames := make([]string, 0)
	if err := q.ApplyQuery(db.Table("information_schema.tables")).Pluck("table_name", &tableNames).Error; err != nil {
		return nil, err
	}
	var cols []dto.DBCol
	q = query.Simple().Equal("table_schema", req.Schema).In("table_name", tableNames).Equal("table_catalog", req.Catalog)
	if req.Type == "mysql" {
		var mSQLCols []dto.DBColMySQL
		if err := q.ApplyQuery(db.Table("information_schema.columns")).Find(&mSQLCols).Error; err != nil {
			return nil, err
		}
		cols = tlf.Map(mSQLCols, func(c dto.DBColMySQL) dto.DBCol {
			return dto.DBCol(c)
		})
	} else {
		if err := q.ApplyQuery(db.Table("information_schema.columns")).Find(&cols).Error; err != nil {
			return nil, err
		}
	}
	res := &dto.Schema{
		Name:       name,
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
