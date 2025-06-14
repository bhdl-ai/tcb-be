package gtype

import (
	"database/sql/driver"
	"encoding/json"
	"strings"

	"tcb-be/pkg/common/errors"
)

type JSON[T any] struct {
	Data T
}

func Wrap[T any](data T) JSON[T] {
	return JSON[T]{Data: data}
}

func (a *JSON[T]) Scan(value any) error {
	str, ok := value.(string)
	if ok {
		// walkaround for python list
		if strings.HasPrefix(str, "['") {
			str = strings.ReplaceAll(str, "'", "\"")
		}
		value = []byte(str)
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("cannot convert value to []byte")
	}
	if len(bytes) == 0 {
		return nil
	}
	return json.Unmarshal(bytes, &a.Data)
}

func (a JSON[T]) Value() (driver.Value, error) {
	return json.Marshal(a.Data)
}

func (a *JSON[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.Data)
}

func (a *JSON[T]) UnmarshalJSON(data []byte) error {
	return json.Unmarshal(data, &a.Data)
}
