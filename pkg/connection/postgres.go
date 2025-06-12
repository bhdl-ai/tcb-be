package connection

import (
	"github.com/samber/do/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"tcb-be/pkg/config"
)

type Postgres struct {
	db *gorm.DB
}

func (p *Postgres) HealthCheck() error {
	sqlDB, err := p.db.DB()
	if err != nil {
		return err
	}
	if err := sqlDB.Ping(); err != nil {
		return err
	}
	return nil
}

func (p *Postgres) Shutdown() error {
	sqlDB, err := p.db.DB()
	if err != nil {
		return err
	}
	if err := sqlDB.Close(); err != nil {
		return err
	}
	return nil
}

func (p *Postgres) DB() *gorm.DB {
	return p.db
}

func NewPostgres(di do.Injector) (*Postgres, error) {
	conf, err := do.Invoke[config.Postgres](di)
	if err != nil {
		return nil, err
	}
	dsn := conf.DSN()
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		return nil, err
	}
	if conf.Debug {
		db = db.Debug()
	}
	return &Postgres{db: db}, nil
}
