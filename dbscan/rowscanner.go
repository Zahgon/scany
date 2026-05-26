package dbscan

import (
	"reflect"
)

type startScannerFunc func(rs *RowScanner, dstValue reflect.Value) error

//go:generate mockery --name startScannerFunc --filename mock_test.go --inpackage

// RowScanner embraces Rows and exposes the Scan method
// that allows scanning data from the current row into the destination.
// The first time the Scan method is called
// it parses the destination type via reflection and caches all required information for further scans.
// Due to this caching mechanism, it's not allowed to call Scan for destinations of different types,
// the behavior is unknown in that case.
// RowScanner doesn't proceed to the next row nor close them, it should be done by the client code.
//
// The main benefit of using this type directly
// is that you can instantiate a RowScanner and manually iterate over the rows
// and control how data is scanned from each row.
// This can be beneficial if the result set is large
// and you don't want to allocate a slice for all rows at once
// as it would be done in ScanAll.
//
// ScanOne and ScanAll both use RowScanner type internally.
type RowScanner struct {
	api                *API
	rows               Rows
	columns            []string
	columnToFieldIndex map[string][]int
	mapElementType     reflect.Type
	started            bool
	scanFn             func(dstVal reflect.Value) error
	start              startScannerFunc
	scans              []any
}

// NewRowScanner is a package-level helper function that uses the DefaultAPI object.
// See API.NewRowScanner for details.
func NewRowScanner(rows Rows) *RowScanner { _ = "STUB: not implemented"; return nil }

// NewRowScanner returns a new instance of the RowScanner.
func (api *API) NewRowScanner(rows Rows) *RowScanner { _ = "STUB: not implemented"; return nil }

// Scan scans data from the current row into the destination.
// On the first call it caches expensive reflection work and uses it the future calls.
// See RowScanner for details.
func (rs *RowScanner) Scan(dst interface{}) error { _ = "STUB: not implemented"; return nil }

func (rs *RowScanner) doScan(dstValue reflect.Value) error { _ = "STUB: not implemented"; return nil }

func startScanner(rs *RowScanner, dstValue reflect.Value) error {
	_ = "STUB: not implemented"
	return nil
}

type noOpScanType struct{}

func (*noOpScanType) Scan(value interface{}) error { _ = "STUB: not implemented"; return nil }

func (rs *RowScanner) scanStruct(structValue reflect.Value) error {
	_ = "STUB: not implemented"
	return nil
}

// Struct may contain embedded structs by ptr that defaults to nil.
// In order to scan values into a nested field,
// we need to initialize all nil structs on its way.

func (rs *RowScanner) scanMap(mapValue reflect.Value) error { _ = "STUB: not implemented"; return nil }

// We can't set reflect values into destination map before scanning them,
// because reflect will set a copy, just like regular map behaves,
// and scan won't modify the map element.

func (rs *RowScanner) scanPrimitive(value reflect.Value) error {
	_ = "STUB: not implemented"
	return nil
}

func (rs *RowScanner) ensureDistinctColumns() error { _ = "STUB: not implemented"; return nil }
