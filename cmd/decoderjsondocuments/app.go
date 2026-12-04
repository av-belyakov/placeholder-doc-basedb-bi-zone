package decoderjsondocuments

import (
	"context"
	"encoding/json/v2"
	"errors"
	"strings"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
)

// NewTest конструктор обработчика JSON сообщения
func NewTest(logger interfaces.Logger) *DecoderJsonDocuments {
	return &DecoderJsonDocuments{logger: logger}
}

// StartTest инициализация обработки
func (s *DecoderJsonDocuments) StartTest(ctx context.Context, b []byte) (chan interfaces.CustomJsonDecoder, error) {
	ch := make(chan interfaces.CustomJsonDecoder)

	var root any
	if err := json.Unmarshal(b, &root); err != nil {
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

	go func() {
		collect(ctx, root, "", ch)

		close(ch)
	}()

	return ch, nil
}

// collect обходит дерево и отправляет в канал скалярные значения
func collect(ctx context.Context, node any, branch string, ch chan<- interfaces.CustomJsonDecoder) {
	if ctx.Err() != nil {
		return
	}

	switch v := node.(type) {
	case map[string]any:
		for key, val := range v {
			collect(ctx, val, joinKey(branch, key), ch)

			//collect(ctx, val, branch, ch)
		}

	case []any:
		for _, val := range v {
			//
			// индекс в ветке обязателен, иначе элементы массива
			// перезаписывают друг друга в out
			//
			//collect(ctx, val, joinKey(branch, strconv.Itoa(i)), ch)
			//
			collect(ctx, val, branch, ch)
		}

	case string:
		ch <- &ChanInputSettings{
			FieldName:   branch, //leafName(branch),
			ValueType:   "string",
			Value:       v,
			FieldBranch: leafName(branch),
		}

	case bool:
		ch <- &ChanInputSettings{
			FieldName:   branch, //leafName(branch),
			ValueType:   "bool",
			Value:       v,
			FieldBranch: leafName(branch),
		}

	case float64:
		ch <- &ChanInputSettings{
			FieldName:   branch, //leafName(branch),
			ValueType:   "float64",
			Value:       v,
			FieldBranch: leafName(branch),
		}

	case nil:
		ch <- &ChanInputSettings{
			FieldName:   branch, //leafName(branch),
			ValueType:   "nil",
			FieldBranch: leafName(branch),
		}
	}
}

func leafName(branch string) string {
	if i := strings.LastIndexByte(branch, '.'); i >= 0 {
		return branch[i+1:]
	}

	return branch
}

func joinKey(branch, key string) string {
	if branch == "" {
		return key
	}

	return branch + "." + key
}

// New конструктор нового обработчика JSON сообщения
func New(logger interfaces.Logger) *DecoderJsonDocuments {
	return &DecoderJsonDocuments{logger: logger}
}

// Start инициализация обработки
func (s *DecoderJsonDocuments) Start(b []byte) chan interfaces.CustomJsonDecoder {
	chanInput := make(chan interfaces.CustomJsonDecoder)

	go func() {
		//для карт
		listMap := map[string]any{}
		if err := json.Unmarshal(b, &listMap); err == nil {
			if len(listMap) == 0 {
				s.logger.Send("error", supportingfunctions.CustomError(errors.New("error decoding the json message, it may be empty")).Error())

				return
			}

			_ = processingReflectMap(chanInput, listMap, "")
		} else {
			// для срезов
			listSlice := []any{}
			if err = json.Unmarshal(b, &listSlice); err != nil {
				s.logger.Send("error", supportingfunctions.CustomError(err).Error())

				return
			}

			if len(listSlice) == 0 {
				s.logger.Send("error", supportingfunctions.CustomError(errors.New("error decoding the json message, it may be empty")).Error())

				return
			}

			_ = processingReflectSlice(chanInput, listSlice, "")
		}

		close(chanInput)
	}()

	return chanInput
}
