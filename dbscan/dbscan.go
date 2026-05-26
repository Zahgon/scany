package dbscan

import (
	"errors"
	"reflect"
	"regexp"
	"sync"
)

// Rows is an abstract database rows that dbscan can iterate over and get the data from.
// This interface is used to decouple from any particular database library.
type Rows interface {
	Close() error
	Err() error
	Next() bool
	Columns() ([]string, error)
	Scan(dest ...interface{}) error
	NextResultSet() bool
}

// ScanAll is a package-level helper function that uses the DefaultAPI object.
// See API.ScanAll for details.
func ScanAll(dst interface{}, rows Rows) error { _ = "STUB: not implemented"; return nil }

// ScanOne is a package-level helper function that uses the DefaultAPI object.
// See API.ScanOne for details.
func ScanOne(dst interface{}, rows Rows) error { _ = "STUB: not implemented"; return nil }

// ScanAllSets is a package-level helper function that uses the DefaultAPI object.
// See API.ScanAllSets for details.
func ScanAllSets(dsts []interface{}, rows Rows) error { _ = "STUB: not implemented"; return nil }

// NameMapperFunc is a function type that maps a struct field name to the database column name.
type NameMapperFunc func(string) string

var (
	matchFirstCapRe = regexp.MustCompile("(.)([A-Z][a-z]+)")
	matchAllCapRe   = regexp.MustCompile("([a-z0-9])([A-Z])")
)

// SnakeCaseMapper is a NameMapperFunc that maps struct field to snake case.
func SnakeCaseMapper(str string) string { _ = "STUB: not implemented"; return "" }

// API is the core type in dbscan. It implements all the logic and exposes functionality available in the package.
// With API type users can create a custom API instance and override default settings hence configure dbscan.
// API should not be copied after first use.
type API struct {
	structTagKey          string
	columnSeparator       string
	fieldMapperFn         NameMapperFunc
	scannableTypesOption  []interface{}
	scannableTypesReflect []reflect.Type
	allowUnknownColumns   bool
	// columnToIndexFieldMapCache stores a map of reflect.Type -> map[string][]int
	columnToIndexFieldMapCache sync.Map
}

// APIOption is a function type that changes API configuration.
type APIOption func(api *API)

// NewAPI creates a new API object with provided list of options.
func NewAPI(opts ...APIOption) (*API, error) { _ = "STUB: not implemented"; return nil, nil }

// WithStructTagKey allows to use a custom struct tag key.
// The default tag key is `db`.
func WithStructTagKey(tagKey string) APIOption { _ = "STUB: not implemented"; return *new(APIOption) }

// WithColumnSeparator allows to use a custom separator character for column name when combining nested structs.
// The default separator is "." character.
func WithColumnSeparator(separator string) APIOption {
	_ = "STUB: not implemented"
	return *new(APIOption)
}

// WithFieldNameMapper allows to use a custom function to map field name to column names.
// The default function is SnakeCaseMapper.
func WithFieldNameMapper(mapperFn NameMapperFunc) APIOption {
	_ = "STUB: not implemented"
	return *new(APIOption)
}

// WithScannableTypes specifies a list of interfaces that underlying database library can scan into.
// In case the destination type passed to dbscan implements one of those interfaces,
// dbscan will handle it as primitive type case i.e. simply pass the destination to the database library.
// Instead of attempting to map database columns to destination struct fields or map keys.
// In order for reflection to capture the interface type, you must pass it by pointer.
//
// For example your database library defines a scanner interface like this:
//
//	type Scanner interface {
//	    Scan(...) error
//	}
//
// You can pass it to dbscan this way:
// dbscan.WithScannableTypes((*Scanner)(nil)).
func WithScannableTypes(scannableTypes ...interface{}) APIOption {
	_ = "STUB: not implemented"
	return *new(APIOption)
}

// WithAllowUnknownColumns allows the scanner to ignore db columns that doesn't exist at the destination.
// The default function is to throw an error when a db column ain't found at the destination.
func WithAllowUnknownColumns(allowUnknownColumns bool) APIOption {
	_ = "STUB: not implemented"
	return *new(APIOption)
}

// StructTagKey returns the struct tag key used by the API.
func (api *API) StructTagKey() string { _ = "STUB: not implemented"; return "" }

// ColumnSeparator returns the column separator used by the API.
func (api *API) ColumnSeparator() string { _ = "STUB: not implemented"; return "" }

// AllowUnknownColumns returns whether the scanner is allowed to ignore
// db columns that doesn't exist at the destination.
func (api *API) AllowUnknownColumns() bool { _ = "STUB: not implemented"; return false }

// ScanAll iterates all rows to the end. After iterating it closes the rows,
// and propagates any errors that could pop up.
// It expects that destination should be a slice. For each row it scans data and appends it to the destination slice.
// ScanAll supports both types of slices: slice of structs by a pointer and slice of structs by value,
// for example:
//
//	type User struct {
//	    ID    string
//	    Name  string
//	    Email string
//	    Age   int
//	}
//
//	var usersByPtr []*User
//	var usersByValue []User
//
// Both usersByPtr and usersByValue are valid destinations for ScanAll function.
//
// Before starting, ScanAll resets the destination slice,
// so if it's not empty it will overwrite all existing elements.
func (api *API) ScanAll(dst interface{}, rows Rows) error { _ = "STUB: not implemented"; return nil }

/* multipleRows. */ /* closeRows. */

// ScanOne iterates all rows to the end and makes sure that there was exactly one row
// otherwise it returns an error. Use NotFound function to check if there were no rows.
// After iterating ScanOne closes the rows,
// and propagates any errors that could pop up.
// It scans data from that single row into the destination.
func (api *API) ScanOne(dst interface{}, rows Rows) error { _ = "STUB: not implemented"; return nil }

/* multipleRows. */ /* closeRows. */

// ScanAllSets iterates all rows to the end and scans data into each destination.
// Multiple destinations is supported by multiple result sets.
func (api *API) ScanAllSets(dsts []interface{}, rows Rows) error {
	_ = "STUB: not implemented"
	//nolint: errcheck
	return nil
}

/* closeRows */

// NotFound returns true if err is a not found error.
// This error is returned by ScanOne if there were no rows.
func NotFound(err error) bool { _ = "STUB: not implemented"; return false }

// ErrNotFound is returned by ScanOne if there were no rows.
var ErrNotFound = errors.New("scany: no row was found")

type sliceDestinationMeta struct {
	val             reflect.Value
	elementBaseType reflect.Type
	elementByPtr    bool
}

func (api *API) processRows(dst interface{}, rows Rows, multipleRows, closeRows bool) error {
	_ = "STUB: not implemented"
	return nil
}

//nolint: errcheck

// Make sure slice is empty.

func (api *API) parseSliceDestination(dst interface{}) (*sliceDestinationMeta, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// If it's a slice of pointers to structs,
// we handle it the same way as it would be slice of struct by value
// and dereference pointers to values,
// because eventually we work with fields.
// But if it's a slice of primitive type e.g. or []string or []*string,
// we must leave and pass elements as is to Rows.Scan().

func scanSliceElement(rs *RowScanner, sliceMeta *sliceDestinationMeta) error {
	_ = "STUB: not implemented"
	return nil
}

// Undo growing the slice. Zero the value to ensure it doesn't retain garbage.

func growSliceByOne(s reflect.Value) {
	_ = "STUB: not implemented"
	// In go 1.20 and above, this could be made simpler (and possibly more efficient)
	// by using Value.Grow.
	return
}

// ScanRow is a package-level helper function that uses the DefaultAPI object.
// See API.ScanRow for details.
func ScanRow(dst interface{}, rows Rows) error { _ = "STUB: not implemented"; return nil }

// ScanRow creates a new RowScanner and calls RowScanner.Scan
// that scans current row data into the destination.
// It's just a helper function if you don't bother with efficiency
// and don't want to instantiate a new RowScanner before iterating the rows,
// so it could cache the reflection work between Scan calls.
// See RowScanner for details.
func (api *API) ScanRow(dst interface{}, rows Rows) error { _ = "STUB: not implemented"; return nil }

func (api *API) isScannableType(dstType reflect.Type) bool { _ = "STUB: not implemented"; return false }

func parseDestination(dst interface{}) (reflect.Value, error) {
	_ = "STUB: not implemented"
	return *new(reflect.Value), nil
}

func mustNewAPI(opts ...APIOption) *API { _ = "STUB: not implemented"; return nil }

// DefaultAPI is the default instance of API with all configuration settings set to default.
var DefaultAPI = mustNewAPI()
