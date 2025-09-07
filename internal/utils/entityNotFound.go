package utils

import "fmt"

type EntityNotFound struct {
	value     any
	attribute string
	table     string
}

func NewEntityNotFound(value any, attribute, table string) *EntityNotFound {
	return &EntityNotFound{
		value:     value,
		attribute: attribute,
		table:     table,
	}
}

func (e *EntityNotFound) Error() string {
	return fmt.Sprintf("%s with %s %v not found", e.table, e.attribute, e.value)
}
