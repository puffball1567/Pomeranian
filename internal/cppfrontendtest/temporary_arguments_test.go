package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendTemporaryArguments(t *testing.T) {
	checkLifetimeMatrix(t, "temporary_arguments")
}

func TestCPPFrontendTemporaryArrayArguments(t *testing.T) {
	checkLifetimeMatrix(t, "temporary_array_arguments")
}

func TestCPPFrontendTemporaryArgumentRejections(t *testing.T) {
	const prefix = `
type Cell = struct { count: int64_t; };
type Frame = struct { cell: Cell; grid: int64_t[2][3]; };
function Make(): Frame { return {}; }
function Row(): int64_t[3] { return [1,2,3]; }
function Edit(n: CppRef<int64_t>): int64_t { n++; return n; }
function Read(n: CppRef<const int64_t>): int64_t { return n; }
function Feed(n: CppRRef<int64_t>): int64_t { return n; }
function Narrow(n: CppRRef<int16_t>): int64_t { return n as int64_t; }
function Ptr(p: CppPtr<const int64_t>): int64_t { return p[0]; }
function View(row: CArrayRef<const int64_t[3]>): int64_t { return row[0]; }
function Change(row: CArrayRef<int64_t[3]>): int64_t { row[0]++; return row[0]; }
function Take(row: CArrayRRef<int64_t[3]>): int64_t { return row[0]; }
function ArrayPtr(row: CArrayPtr<const int64_t[3]>): int64_t { return row[0][0]; }
function Value(row: CppRef<const int64_t[3]>): int64_t { return row[0]; }
function result(): int64_t {
	let frame: Frame = {};
	const frozen: Frame = {};
`
	frontend := buildFrontend(t)
	for name, tc := range map[string]struct{ expr, reason string }{
		"mutable field":             {"Edit(Make().cell.count)", "named storage"},
		"mutable row":               {"Change(Make().grid[1])", "named storage"},
		"member address":            {"Ptr(addressOf(Make().cell.count))", "named storage"},
		"row address":               {"ArrayPtr(addressOf(Make().grid[0]))", "named storage"},
		"move temporary":            {"Feed(move(Make().cell.count))", "named storage"},
		"move temporary row":        {"Take(move(Make().grid[1]))", "named storage"},
		"named scalar":              {"Feed(frame.cell.count)", "move(storage)"},
		"named row":                 {"Take(frame.grid[1])", "move(storage)"},
		"const field":               {"Feed(move(frozen.cell.count))", "writable storage"},
		"const row":                 {"Take(move(frozen.grid[1]))", "writable storage"},
		"wrong width":               {"Narrow(Make().cell.count)", "exact type"},
		"wrong rank":                {"View(Make().grid)", "exact type"},
		"inline as value":           {"Value(Make().grid[0])", "representation"},
		"value as inline":           {"View(Row())", "named storage"},
		"temporary value subscript": {"Read(Row()[1])", "temporary value"},
		"row index":                 {"Take(Make().grid[2])", "out of bounds"},
		"column index":              {"Read(Make().grid[1][3])", "out of bounds"},
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, prefix+"return "+tc.expr+";}")
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.reason) {
				t.Fatalf("want %q, got %v %s", tc.reason, err, diag)
			}
		})
	}
}
