package datamodels

import (
	"errors"
	"fmt"
	"strings"
)

//**************** EventObject ***************

// NewEventObject создает новый объект типа EventObject
func NewEventObject() *EventObject {
	return &EventObject{
		CreatedAt: "1970-01-01T00:00:00+00:00",
	}
}

func (e *EventObject) Get() *EventObject {
	return e
}

// GetStatus значение поля Status
func (e *EventObject) GetStatus() string {
	return e.Status
}

// SetValueStatus значение поля Status
func (e *EventObject) SetValueStatus(v string) error {
	e.Status = v

	return nil
}

// SetAnyStatus значение поля Status
func (e *EventObject) SetAnyStatus(i any) error {
	return e.SetValueStatus(fmt.Sprint(i))
}

// GetCreatedAt время создания в формате RFC3339
func (e *EventObject) GetCreatedAt() string {
	return e.CreatedAt
}

// SetValueCreatedAt время создания в формате RFC3339
func (e *EventObject) SetValueCreatedAt(v string) error {
	e.CreatedAt = v

	return nil
}

// SetAnyCreatedAt время создания
func (e *EventObject) SetAnyCreatedAt(a any) error {
	//tmp := supportingfunctions.ConversionAnyToInt(i)
	//return e.SetValueCreatedAt(supportingfunctions.GetDateTimeFormatRFC3339(int64(tmp)))
	if v, ok := a.(string); ok {
		return e.SetValueCreatedAt(v)
	}

	return errors.New("type conversion error for field 'createdAt'")
}

// GetTitle заголовок
func (e *EventObject) GetTitle() string {
	return e.Title
}

// SetValueTitle заголовок
func (e *EventObject) SetValueTitle(v string) error {
	e.Title = v

	return nil
}

// SetAnyTitle заголовок
func (e *EventObject) SetAnyTitle(i any) error {
	return e.SetValueTitle(fmt.Sprint(i))
}

// GetDescription описание
func (e *EventObject) GetDescription() string {
	return e.Description
}

// SetValueDescription описание
func (e *EventObject) SetValueDescription(v string) error {
	v = strings.ReplaceAll(v, "\t", "")
	v = strings.ReplaceAll(v, "\n", "")

	e.Description = v

	return nil
}

// SetAnyDescription описание
func (e *EventObject) SetAnyDescription(i any) error {
	str := fmt.Sprint(i)
	str = strings.ReplaceAll(str, "\t", "")
	str = strings.ReplaceAll(str, "\n", "")

	return e.SetValueDescription(str)
}

// GetSeverity значение поля Severity
func (e *EventObject) GetSeverity() uint64 {
	return e.Severity
}

// SetValueSeverity значение поля Severity
func (e *EventObject) SetValueSeverity(v string) error {
	// 1 - (L) Low
	// 2 - (M) Medium
	// 3 - (H) High
	switch v {
	case "Low":
		e.Severity = 1

	case "Medium":
		e.Severity = 2

	case "High":
		e.Severity = 3

	}

	return nil
}

// SetAnySeverity значение поля Severity
func (e *EventObject) SetAnySeverity(i any) error {
	return e.SetValueSeverity(fmt.Sprint(i))
}

// GetCaseId идентификатор кейса
func (e *EventObject) GetCaseId() string {
	return e.CaseId
}

// SetValueCaseId идентификатор кейса
func (e *EventObject) SetValueCaseId(v string) error {
	e.CaseId = v

	return nil
}

// SetAnyCaseId идентификатор кейса
func (e *EventObject) SetAnyCaseId(i any) error {
	return e.SetValueCaseId(fmt.Sprint(i))
}
