package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendArrayElementAliases(t *testing.T) {
	checkDecisionConditionMatrix(t, "array_aliases", "clang++", "g++")
}

func TestCPPFrontendArrayElementAliasRejections(t *testing.T) {
	const source = `
type Cell = struct { count: int64_t; };
type Frame = struct { cells: Cell[2][2]; };
function Edit(dst: CppRef<int64_t>): int64_t { dst++; return dst; }
function Store(dst: CppPtr<Cell>): int64_t { dst[0].count++; return dst[0].count; }
function result(): int64_t {
    let a: int64_t[2] = [1, 2];
    const b: int64_t[2] = [3, 4];
    let frame: Frame = {};
    const view: CppRef<Frame> = frame;
    const p: CppPtr<Frame> = addressOf(frame);
    let i = 0;
`
	for name, tc := range map[string]struct{ body, diagnostic string }{
		"local end":           {"let x: CppRef<int64_t> = a[2]; return x;", "out of bounds"},
		"negative":            {"return Edit(a[-1]);", "index"},
		"boolean index":       {"return Edit(a[i == 0]);", "integer"},
		"const array":         {"return Edit(b[1]);", "writable storage"},
		"const pointer":       {"const q: CppPtr<int64_t> = addressOf(b[1]); q[0]++; return i;", "const value"},
		"first extent":        {"return Store(addressOf(frame.cells[2][0]));", "out of bounds"},
		"second extent":       {"return Edit(frame.cells[0][2].count);", "out of bounds"},
		"partial row":         {"return Store(addressOf(frame.cells[0]));", "exact type"},
		"const root":          {"return Store(addressOf(view.cells[1][1]));", "writable storage"},
		"const field":         {"let x: CppRef<int64_t> = view.cells[1][0].count; return x;", "const value"},
		"pointer offset":      {"return Edit(p[1].cells[0][0].count);", "literal index 0"},
		"dynamic const field": {"return Edit(view.cells[1][i].count);", "writable storage"},
		"temporary":           {"return Edit([1,2][0]);", "named storage"},
		"wrong type":          {"const q: CppPtr<uint32_t> = addressOf(a[1]); return i;", "exact type"},
	} {
		t.Run(name, func(t *testing.T) {
			out, diagnostic, err := invoke(t, buildFrontend(t), source+tc.body+"}")
			if err == nil || len(out) != 0 || !strings.Contains(diagnostic, tc.diagnostic) {
				t.Fatalf("expected %q, got %v %s", tc.diagnostic, err, diagnostic)
			}
		})
	}
}
