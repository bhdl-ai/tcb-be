package preload

import (
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Applier interface {
	ApplyPreload(db *gorm.DB) *gorm.DB
}

type preloadType int

const (
	normal preloadType = iota
	join
	innerJoin
	lock
)

type Preloader struct {
	pType preloadType
	value string
	args  []any
	_     func(db *gorm.DB) *gorm.DB
}

func (p Preloader) ApplyPreload(db *gorm.DB) *gorm.DB {
	switch p.pType {
	case join:
		return db.Joins(p.value, p.args...)
	case innerJoin:
		return db.InnerJoins(p.value, p.args...)
	case normal:
		return db.Preload(p.value, p.args...)
	}
	return db
}

func InnerJoin(name string, args ...any) Preloader {
	return Preloader{
		pType: innerJoin,
		value: name,
		args:  args,
	}
}

func Join(name string, args ...any) Preloader {
	return Preloader{
		pType: join,
		value: name,
		args:  args,
	}
}

func Preload(name string, args ...any) Preloader {
	return Preloader{
		pType: normal,
		value: name,
		args:  args,
	}
}

type ClauseApplier struct {
	clauses []clause.Expression
}

func (c ClauseApplier) ApplyPreload(db *gorm.DB) *gorm.DB {
	return db.Clauses(c.clauses...)
}

func Lock(strength string, options ...string) ClauseApplier {
	return ClauseApplier{
		clauses: []clause.Expression{
			clause.Locking{
				Strength: strength,
				Options:  strings.Join(options, " "),
			}},
	}
}
