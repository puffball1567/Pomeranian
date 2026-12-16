package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendFixedArrayReferences(t *testing.T) {
	checkDecisionConditionMatrix(t, "fixed_array_references", "clang++", "g++")
}

func TestCPPFrontendFixedArrayReferenceLifetime(t *testing.T) {
	checkDecisionConditionMatrix(t, "fixed_array_lifetime", "clang++", "g++")
}

func TestCPPFrontendFixedArrayReferenceRejections(t *testing.T) {
	const prefix = `
type Frame = struct { data: int64_t[2][3]; };
function Change(row: CppRef<int64_t[3]>): int64_t { row[0]++; return row[0]; }
function Read(row: CppRef<const int64_t[3]>): int64_t { return row[0]; }
function Write(row: CppPtr<int64_t[3]>): int64_t { row[0][0]++; return row[0][0]; }
function result(): int64_t {
    let grid: int64_t[2][3] = [[1,2,3], [4,5,6]];
    let frame: Frame = {};
    const row: int64_t[3] = [1,2,3];
    const p: CppPtr<int64_t[3]> = addressOf(grid[0]);
    let i = 1;
`
	frontend := buildFrontend(t)
	for name, tc := range map[string]struct{ body, reason string }{
		"rank":                  {"return Change(grid);", "exact type"},
		"extent":                {"let r: CppRef<int64_t[2]> = grid[0]; return r[0];", "exact type"},
		"element type":          {"let r: CppRef<uint64_t[3]> = grid[0]; return 0;", "exact type"},
		"read only":             {"return Change(row);", "writable storage"},
		"forward const":         {"return Write(addressOf(row));", "writable storage"},
		"const pointer write":   {"const q: CppPtr<int64_t[3]> = addressOf(row); q[0][1]++; return 0;", "const value"},
		"const reference write": {"const r: CppRef<int64_t[3]> = grid[0]; r[2] = 1; return 0;", "mutable"},
		"temporary":             {"return Change([1, 2, 3]);", "named storage"},
		"temporary address":     {"return Write(addressOf([1, 2, 3]));", "named storage"},
		"out of range":          {"return Read(grid[2]);", "out of bounds"},
		"noninteger row":        {"return Change(grid[i == 0]);", "integer"},
		"pointer offset":        {"p[1][0]++; return 0;", "literal index 0"},
		"pointer bound":         {"p[0][3] = 1; return 0;", "out of bounds"},
		"bare pointer":          {"return Change(p);", "explicit [0]"},
		"inline field":          {"let r: CppRef<int64_t[2][3]> = frame.data; return 0;", "inline array"},
		"inline row":            {"return Change(frame.data[1]);", "inline array"},
		"inline pointer":        {"return Write(addressOf(frame.data[0]));", "inline array"},
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, prefix+tc.body+"}")
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.reason) {
				t.Fatalf("want %q, got %v %s", tc.reason, err, diag)
			}
		})
	}
}
