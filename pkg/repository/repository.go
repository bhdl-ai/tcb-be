package repository

import (
	"context"
	"github.com/samber/do/v2"
	"log/slog"

	"gorm.io/gorm"

	"tcb-be/pkg/common/ctx_key"
	"tcb-be/pkg/common/errors"
	"tcb-be/pkg/common/logic/query"
	"tcb-be/pkg/common/logic/query/pagination"
	"tcb-be/pkg/common/logic/query/preload"
	"tcb-be/pkg/connection"
	"tcb-be/pkg/model"
)

type TransactionKey string

const txKey TransactionKey = "_tx"

type IRepository[T model.IModel] interface {
	DB(ctx context.Context) *gorm.DB
	Create(ctx context.Context, data T) error
	CreateMany(ctx context.Context, data []T, batchSize int) error
	Save(ctx context.Context, data T) error
	Update(ctx context.Context, data map[string]interface{}, model T) error
	FindByID(ctx context.Context, id uint, preloads ...preload.Applier) (T, error)
	FindByGUID(ctx context.Context, guid string, preloads ...preload.Applier) (T, error)
	FindFirst(ctx context.Context, q query.Applier, preloads ...preload.Applier) (T, error)
	FindMany(ctx context.Context, q query.Applier, p *pagination.Page, preloads ...preload.Applier) ([]T, error)
	Count(ctx context.Context, q query.Applier, preloads ...preload.Applier) (int64, error)
	Delete(ctx context.Context, q query.Applier) error
	BeginTX(ctx context.Context, fn func(ctx context.Context) error) error
}

type Repository[T model.IModel] struct {
	db *gorm.DB
}

func NewRepository[T model.IModel](di do.Injector) (Repository[T], error) {
	conn, err := do.Invoke[*connection.Postgres](di)
	if err != nil {
		return Repository[T]{}, err
	}
	var m T
	return Repository[T]{conn.DB()}, conn.DB().AutoMigrate(m)
}

func (r *Repository[T]) DB(ctx context.Context) *gorm.DB {
	if tx, ok := ctx.Value(txKey).(*gorm.DB); ok {
		return tx
	}
	return r.db
}

func (r *Repository[T]) Create(ctx context.Context, data T) error {
	user := ctx_key.GetUser(ctx)
	data.SetCreatedBy(user)
	data.SetUpdatedBy(user)
	return r.DB(ctx).Model(data).Create(data).Error
}

func (r *Repository[T]) CreateMany(ctx context.Context, data []T, batchSize int) error {
	user := ctx_key.GetUser(ctx)
	for i := range data {
		data[i].SetCreatedBy(user)
		data[i].SetUpdatedBy(user)
	}
	return r.DB(ctx).Model(data).CreateInBatches(data, batchSize).Error
}

// Use this method to perform partial updates or updates with zero values
func (r *Repository[T]) Update(ctx context.Context, data map[string]interface{}, model T) error {
	user := ctx_key.GetUser(ctx)
	data["updated_by"] = user
	return r.DB(ctx).Model(model).Updates(data).Error
}

func (r *Repository[T]) Save(ctx context.Context, data T) error {
	user := ctx_key.GetUser(ctx)
	data.SetUpdatedBy(user)
	db := r.DB(ctx)
	return db.Save(data).Error
}

func (r *Repository[T]) FindByID(ctx context.Context, id uint, preloads ...preload.Applier) (T, error) {
	var data T
	db := r.DB(ctx).Model(data)
	for _, p := range preloads {
		db = p.ApplyPreload(db)
	}
	if err := db.Where("id = ?", id).First(&data).Error; err != nil {
		return data, err
	}
	return data, nil
}

func (r *Repository[T]) FindByGUID(ctx context.Context, guid string, preloads ...preload.Applier) (T, error) {
	var data T
	db := r.DB(ctx).Model(data)
	for _, p := range preloads {
		db = p.ApplyPreload(db)
	}
	if err := db.Where("guid = ?", guid).First(&data).Error; err != nil {
		return data, err
	}
	return data, nil
}

func (r *Repository[T]) FindFirst(ctx context.Context, q query.Applier, preloads ...preload.Applier) (T, error) {
	var data T
	db := r.DB(ctx).Model(data)
	db = q.ApplyQuery(db)
	for _, p := range preloads {
		db = p.ApplyPreload(db)
	}
	if err := db.First(&data).Error; err != nil {
		return data, err
	}
	return data, nil
}

func (r *Repository[T]) Count(ctx context.Context, q query.Applier, preloads ...preload.Applier) (int64, error) {
	db := r.DB(ctx).Model(new(T))
	db = q.ApplyQuery(db)
	for _, p := range preloads {
		db = p.ApplyPreload(db)
	}
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return 0, err
	}
	return total, nil
}

func (r *Repository[T]) FindMany(ctx context.Context, q query.Applier, p *pagination.Page, preloads ...preload.Applier) ([]T, error) {
	db := r.DB(ctx).Model(new(T))
	// count
	db = q.ApplyQuery(db)
	for _, pl := range preloads {
		db = pl.ApplyPreload(db)
	}
	var res []T
	if p != nil {
		var total int64
		if err := db.Count(&total).Error; err != nil {
			return nil, err
		}
		db = p.Apply(db)
		p.SetTotal(total)
	}
	// query
	if err := db.Find(&res).Error; err != nil {
		return nil, err
	}
	return res, nil
}

func (r *Repository[T]) Delete(ctx context.Context, q query.Applier) error {
	db := r.DB(ctx)
	db = q.ApplyQuery(db)

	if err := db.Delete(new(T)).Error; err != nil {
		return err
	}
	return nil
}

func (r *Repository[T]) BeginTX(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.DB(ctx).Transaction(func(tx *gorm.DB) (err error) {
		defer func() {
			if p := recover(); p != nil {
				slog.ErrorContext(ctx, "panic", "trace", p)
				tx.Rollback()
				err = errors.New("panic: %v", p)
			}
		}()
		ctx = context.WithValue(ctx, txKey, tx)
		err = fn(ctx)
		return err
	})
}
