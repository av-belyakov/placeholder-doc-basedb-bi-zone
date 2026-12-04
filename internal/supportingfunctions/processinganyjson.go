package supportingfunctions

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

func ProcessingAnyJSON(_ context.Context, data []byte) (map[string]Element, error) {
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, err
	}

	switch root := root.(type) {
	case map[string]any:
		if len(root) == 0 {
			return nil, errors.New("error decoding the json file, it may be empty")
		}
	case []any:
		if len(root) == 0 {
			return nil, errors.New("error decoding the json message, it may be empty")
		}
	default:
		return nil, errors.New("unsupported json: expected object or array")
	}

	elements := make(map[string]Element)
	collect(root, "", elements)
	return elements, nil
}

// collect обходит дерево и складывает скалярные значения в out.
func collect(node any, branch string, out map[string]Element) {
	switch v := node.(type) {
	case map[string]any:
		for key, val := range v {
			collect(val, joinKey(branch, key), out)
		}

	case []any:
		for i, val := range v {
			// индекс в ветке обязателен, иначе элементы массива
			// перезаписывают друг друга в out
			collect(val, joinKey(branch, strconv.Itoa(i)), out)
		}

	case nil:
		// null пропускаем, как в исходной версии

	case string:
		out[branch] = Element{CommonValues{
			FieldName: leafName(branch), ValueType: "string", Value: v,
		}}

	case bool:
		out[branch] = Element{CommonValues{
			FieldName: leafName(branch), ValueType: "bool", Value: v,
		}}

	case float64:
		out[branch] = Element{CommonValues{
			FieldName: leafName(branch), ValueType: "float", Value: v,
		}}
	}
}

func joinKey(branch, key string) string {
	if branch == "" {
		return key
	}
	return branch + "." + key
}

func leafName(branch string) string {
	if i := strings.LastIndexByte(branch, '.'); i >= 0 {
		return branch[i+1:]
	}
	return branch
}
