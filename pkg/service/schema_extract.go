package service

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/do/v2"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"tcb-be/pkg/common/api"
	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/memcache"
	"tcb-be/pkg/common/utility/tlf"
	"tcb-be/pkg/dto"
)

type SchemaExtractService interface {
	ExtractSchema(ctx context.Context, req dto.ExtractSchema) (api.IResponse, error)
	ExtractTable(ctx context.Context, req dto.ExtractTable) (api.IResponse, error)
	ExtractSchemaInternal(req dto.ExtractSchema) (*dto.Schema, error)
}

type schemaExtractService struct {
	dbCache memcache.Cache[*gorm.DB]
}

func NewSchemaExtractService(di do.Injector) (SchemaExtractService, error) {
	return &schemaExtractService{
		dbCache: memcache.New[*gorm.DB](time.Minute * 30),
	}, nil

}

func hashDB(dsn string, catalog string, schema string) string {
	return fmt.Sprintf("%s:%s:%s", dsn, catalog, schema)
}

func (s *schemaExtractService) ExtractTable(ctx context.Context, req dto.ExtractTable) (api.IResponse, error) {
	db, err := s.getDB(req.Type, req.DSN, req.Catalog, req.Schema)
	if err != nil {
		return nil, err
	}
	p := &req.Page
	db = db.Table(req.Table)
	db = p.Apply(db)
	it, err := db.Rows()
	if err != nil {
		return nil, err
	}
	defer it.Close()
	res := make([]dto.Row, 0)
	for it.Next() {
		var now map[string]any
		if err := db.ScanRows(it, &now); err != nil {
			return nil, err
		}
		res = append(res, now)
	}
	if len(res) > 0 {
		res = res[1:]
	}
	return api.Success(res).WithPagination(p).WithMessage("ok"), nil
}

func (s *schemaExtractService) ExtractSchema(ctx context.Context, req dto.ExtractSchema) (api.IResponse, error) {
	res, err := s.ExtractSchemaInternal(req)
	if err != nil {
		return nil, err
	}
	return api.Success(res).WithMessage("success"), nil
}

func (s *schemaExtractService) getDB(dbType string, dsn string, catalog string, schema string) (*gorm.DB, error) {
	key := hashDB(dsn, catalog, schema)
	if db, ok := s.dbCache.Get(key); ok {
		return db, nil
	}
	var dialect gorm.Dialector
	switch dbType {
	case "mysql":
		dialect = mysql.Open(dsn)
	case "postgresql", "pq":
		dialect = postgres.Open(dsn)
	default:
		return nil, errors.BadRequest("unsupported(yet) database type: %s", dbType)
	}
	db, err := gorm.Open(dialect, &gorm.Config{})
	if err != nil {
		return nil, errors.BadRequest("failed to connect to database: %s", err.Error())
	}
	s.dbCache.Set(key, db)
	return db, nil
}

func (s *schemaExtractService) ExtractSchemaInternal(req dto.ExtractSchema) (*dto.Schema, error) {
	name := ""
	switch req.Type {
	case "mysql":
		name = req.Schema
	case "postgresql", "pq":
		name = req.Catalog + "." + req.Schema
	default:
		return nil, errors.BadRequest("unsupported(yet) database type: %s", req.Type)
	}
	db, err := s.getDB(req.Type, req.DSN, req.Catalog, req.Schema)
	if err != nil {
		return nil, err
	}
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
