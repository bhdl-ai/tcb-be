package query

import (
	"fmt"

	"gorm.io/gorm"

	"tcb-be/pkg/common/utility/tlf"
)

type Applier interface {
	ApplyQuery(db *gorm.DB) *gorm.DB
}

type SimpleQuery map[string][]any

func Simple() SimpleQuery {
	return make(SimpleQuery)
}

func (s SimpleQuery) ApplyQuery(db *gorm.DB) *gorm.DB {
	for k, v := range s {
		db = db.Where(k, v...)
	}
	return db
}

func (s SimpleQuery) Equal(key string, value any) SimpleQuery {
	if tlf.IsZero(value) {
		return s
	}
	s[fmt.Sprintf("%v = ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) Diff(key string, value any) SimpleQuery {
	if tlf.IsZero(value) {
		return s
	}
	s[fmt.Sprintf("%v <> ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) Contain(key, value string) SimpleQuery {
	if value == "" {
		return s
	}
	s[fmt.Sprintf("%v LIKE ?", key)] = []any{fmt.Sprintf("%%%v%%", value)}
	return s
}

func (s SimpleQuery) StartWith(key, value string) SimpleQuery {
	if value == "" {
		return s
	}
	s[fmt.Sprintf("%v LIKE ?", key)] = []any{fmt.Sprintf("%v%%", value)}
	return s
}

func (s SimpleQuery) EndWith(key, value string) SimpleQuery {
	if value == "" {
		return s
	}
	s[fmt.Sprintf("%v LIKE ?", key)] = []any{fmt.Sprintf("%%%v", value)}
	return s
}

func (s SimpleQuery) GT(key string, value any) SimpleQuery {
	s[fmt.Sprintf("%v > ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) GTE(key string, value any) SimpleQuery {
	s[fmt.Sprintf("%v >= ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) LT(key string, value any) SimpleQuery {
	s[fmt.Sprintf("%v < ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) LTE(key string, value any) SimpleQuery {
	s[fmt.Sprintf("%v <= ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) In(key string, value any) SimpleQuery {
	s[fmt.Sprintf("%v IN ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) NotIn(key string, value any) SimpleQuery {
	s[fmt.Sprintf("%v NOT IN ?", key)] = []any{value}
	return s
}

func (s SimpleQuery) Null(key string) SimpleQuery {
	s[fmt.Sprintf("%v IS NULL", key)] = []any{}
	return s
}

func (s SimpleQuery) NotNull(key string) SimpleQuery {
	s[fmt.Sprintf("%v IS NOT NULL", key)] = []any{}
	return s
}

func (s SimpleQuery) Custom(query string, value ...any) SimpleQuery {
	s[query] = value
	return s
}
