package utility

import "encoding/json"

func MapToStruct[T any](m any) (T, error) {
	var result T
	raw, err := json.Marshal(m)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return result, err
	}
	return result, nil
}

type Map map[string]any

func (m Map) String() string {
	raw, err := json.Marshal(m)
	if err != nil {
		return "null"
	}
	return string(raw)
}

func StructToMap(m any) Map {
	var result Map
	raw, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}
	return result
}
