package datamodels

import (
	"errors"
	"fmt"
)

//**************** Event временное решение ***************

// NewEvent создает новый объект типа Event
func NewEvent() *Event {
	return &Event{
		StartDate: "1970-01-01T00:00:00+00:00",
		Object:    *NewEventObject(), // временное решение
	}
}

func (e *Event) Get() *Event {
	return e
}

// GetStartDate начальная дата в формате RFC3339
func (e *Event) GetStartDate() string {
	return e.StartDate
}

// SetValueStartDate начальная дата в формате RFC3339
func (e *Event) SetValueStartDate(v string) error {
	e.StartDate = v

	return nil
}

// SetAnyStartDate начальная дата
func (e *Event) SetAnyStartDate(a any) error {
	//tmp := supportingfunctions.ConversionAnyToInt(i)
	//return e.SetValueStartDate(supportingfunctions.GetDateTimeFormatRFC3339(int64(tmp)))

	if v, ok := a.(string); ok {
		return e.SetValueStartDate(v)
	}

	return errors.New("type conversion error for field 'startDate'")
}

// GetObjectId идентификатор объекта
func (e *Event) GetObjectId() string {
	return e.ObjectId
}

// SetValueObjectId идентификатор объекта
func (e *Event) SetValueObjectId(v string) error {
	e.ObjectId = v

	return nil
}

// SetAnyObjectId идентификатор объекта
func (e *Event) SetAnyObjectId(i any) error {
	return e.SetValueObjectId(fmt.Sprint(i))
}

// GetOperation операция
func (e *Event) GetOperation() string {
	return e.Operation
}

// SetValueOperation операция
func (e *Event) SetValueOperation(v string) error {
	e.Operation = v

	return nil
}

// SetAnyOperation операция
func (e *Event) SetAnyOperation(i any) error {
	return e.SetValueOperation(fmt.Sprint(i))
}
