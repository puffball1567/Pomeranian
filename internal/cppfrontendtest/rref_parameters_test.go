package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendRRefParameters(t *testing.T) {
	checkDecisionConditionMatrix(t, "rref_parameters", "clang++", "g++")
}

func TestCPPFrontendRRefParameterRejections(t *testing.T) {
	const prefix = `
type Cell = struct { count: int64_t; };
function Add(slot: CppRRef<int64_t>): int64_t { slot++; return slot; }
function View(slot: CppRRef<const int64_t>): int64_t { return slot; }
function Read(slot: CppRef<const int64_t>): int64_t { return slot; }
function result(): int64_t {
    let x: int64_t = 1;
    const y: int64_t = 2;
    let cell: Cell = {};
    let items: int64_t[2] = [1,2];
    const p: CppPtr<int64_t> = addressOf(x);
`
	frontend := buildFrontend(t)
	for name, tc := range map[string]struct{ body, reason string }{
		"bare local":           {"return Add(x);", "move(storage)"},
		"bare field":           {"return Add(cell.count);", "move(storage)"},
		"bare slot":            {"return Add(items[1]);", "move(storage)"},
		"bare const":           {"return View(y);", "move(storage)"},
		"named rvalue":         {"let a: CppRRef<int64_t> = move(x); return Add(a);", "move(storage)"},
		"const local":          {"return Add(move(y));", "writable storage"},
		"const view":           {"const ref: CppRef<Cell> = cell; return Add(move(ref.count));", "writable storage"},
		"wrong width":          {"let z: int32_t = 3; return Add(move(z));", "exact type"},
		"out of range":         {"return Add(move(items[2]));", "out of bounds"},
		"pointer offset":       {"return Add(move(p[1]));", "literal index 0"},
		"multiple arguments":   {"return Add(move(x, y));", "move(storage)"},
		"nested move":          {"return Add(move(move(x)));", "named storage"},
		"temporary projection": {"return Read([1, 2][0]);", "named storage"},
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, prefix+tc.body+"}")
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.reason) {
				t.Fatalf("want %q, got %v %s", tc.reason, err, diag)
			}
		})
	}
	for name, fn := range map[string]string{
		"const write":     "function F(a: CppRRef<const int64_t>): void { a++; }",
		"discard const":   "function F(a: CppRRef<const int64_t>): int64_t { return Add(move(a)); }",
		"named parameter": "function F(a: CppRRef<int64_t>): int64_t { return Add(a); }",
		"export":          "export function F(a: CppRRef<int64_t>): int64_t { return a; }",
		"default":         "function F(a: CppRRef<int64_t> = 1): int64_t { return a; }",
		"owner":           "function F(a: CppRRef<Box<int64_t>>): void {}",
	} {
		t.Run(name, func(t *testing.T) {
			source := "function Add(a: CppRRef<int64_t>): int64_t { return a; }" + fn + "function result():int64_t{return 1;}"
			out, diag, err := invoke(t, frontend, source)
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatalf("expected rejected signature or use: %v %s", err, diag)
			}
		})
	}
}
