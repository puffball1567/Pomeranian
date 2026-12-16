package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendCArrayReferences(t *testing.T) {
	checkDecisionConditionMatrix(t, "c_array_references", "clang++", "g++")
}

func TestCPPFrontendCArrayReferenceLengths(t *testing.T) {
	checkDecisionConditionMatrix(t, "c_array_lengths", "clang++", "g++")
}

func TestCPPFrontendCArrayReferenceRejections(t *testing.T) {
	const prefix = `
type Frame = struct { grid: int64_t[2][3]; };
function Change(row: CArrayRef<int64_t[3]>): int64_t { row[1]++; return row[1]; }
function Read(row: CArrayRef<const int64_t[3]>): int64_t { return row[1]; }
function result(): int64_t {
    let frame: Frame = {};
    const other: Frame = {};
    let values: int64_t[3] = [1,2,3];
    let grid: CArrayRef<int64_t[2][3]> = frame.grid;
    const ptr: CArrayPtr<int64_t[3]> = addressOf(other.grid[0]);
    let i = 0;
`
	frontend := buildFrontend(t)
	for name, tc := range map[string]struct{ body, reason string }{
		"value array":          {"return Read(values);", "exact type"},
		"wrong representation": {"let row: CppRef<int64_t[3]> = grid[0]; return row[0];", "inline array"},
		"wrong pointer":        {"const p: CppPtr<int64_t[3]> = addressOf(grid[0]); return 0;", "inline array"},
		"wrong extent":         {"let r: CArrayRef<int64_t[2]> = frame.grid[0]; return 0;", "exact type"},
		"wrong rank":           {"return Change(frame.grid);", "exact type"},
		"wrong element":        {"let r: CArrayRef<uint64_t[3]> = grid[0]; return 0;", "exact type"},
		"scalar":               {"let r: CArrayRef<int64_t> = grid[0][0]; return 0;", "nonempty"},
		"temporary":            {"return Read([1,2,3]);", "named storage"},
		"dynamic const row":    {"return Change(other.grid[i]);", "writable storage"},
		"out of bounds":        {"return Change(frame.grid[2]);", "out of bounds"},
		"const member":         {"return Change(other.grid[0]);", "writable storage"},
		"const pointer":        {"ptr[0][1]++; return 0;", "const value"},
		"const forwarding":     {"return Change(ptr[0]);", "writable storage"},
		"pointer offset":       {"return ptr[1][0];", "literal index 0"},
		"assign row":           {"grid[1] = values; return 0;", "as a whole"},
		"assign array":         {"grid = [[1,2,3],[4,5,6]]; return 0;", "as a whole"},
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, prefix+tc.body+"}")
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.reason) {
				t.Fatalf("want %q, got %v %s", tc.reason, err, diag)
			}
		})
	}
}
