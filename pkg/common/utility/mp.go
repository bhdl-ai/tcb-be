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

func StructToMap[T any](m T) map[string]any {
	var result map[string]any
	raw, err := json.Marshal(m)
	if err != nil {
		return nil
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil
	}
	return result
}
