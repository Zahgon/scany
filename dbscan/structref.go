package dbscan

import (
	"reflect"
)

type toTraverse struct {
	Type         reflect.Type
	IndexPrefix  []int
	ColumnPrefix string
}

func (api *API) getColumnToFieldIndexMap(structType reflect.Type) map[string][]int {
	_ = "STUB: not implemented"
	return nil
}

func (api *API) buildColumnToFieldIndexMap(structType reflect.Type) map[string][]int {
	_ = "STUB: not implemented"
	return nil
}

// Field is unexported, skip it.

// Field is ignored, skip it.

// If "db" tag is present for embedded struct
// use it with "." to prefix all column from the embedded struct.
// the default behavior is to propagate columns as is.

func (api *API) buildColumn(parts ...string) string { _ = "STUB: not implemented"; return "" }

func initializeNested(structValue reflect.Value, fieldIndex []int) {
	_ = "STUB: not implemented"
	return
}

// Create a new instance of a struct and set it to field,
// if field is a nil pointer to a struct.
