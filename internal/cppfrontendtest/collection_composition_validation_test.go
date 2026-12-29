package cppfrontendtest

import (
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

func TestCPPFrontendSelectionBeforeConsume(t *testing.T) {
	const source = `
function values(p: Box<int64_t>): Array<int64_t> { return [boxRead(p)]; }
function drop(p: Box<int64_t>): int64_t { const moved = p; return boxRead(moved) + 1; }
function yes(v: int64_t): boolean { return true; }
function result(): int64_t {
  let owner: Box<int64_t> = box(42);
  return findOr(values(owner), yes, drop(owner));
}`
	cpp, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp", Executable: true})
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}

func TestCPPFrontendCollectionComposition(t *testing.T) {
	const helpers = `function input(owner: Box<int64_t>): Array<int64_t> { return [boxRead(owner)]; }`
	for _, tc := range []struct{ name, body string }{
		{"fixed map values", `const rows:Array<{key:int64_t,value:int64_t[2]}> = [{key:1,value:[2,3]}]; return len(mapFromEntries(rows));`},
		{"nested array field", `const rows:Array<{items:Array<int64_t>}> = []; return rows.length;`},
		{"nested map field", `const rows:Array<{table:Map<int64_t,int64_t>}> = []; return rows.length;`},
		{"callback field", `const rows:Array<{callback:()=>int64_t}> = []; return rows.length;`},
		{"empty fixed rows", `const rows:Array<Array<int64_t>[0]> = []; return rows.length;`},
		{"map iteration", `for (const item of new Map<int64_t, int64_t>()) {} return 0;`},
		{"mixed concat", `const fixed: int64_t[1] = [1]; return concat(xs, fixed).length;`},
		{"fixed rows", `return map(xs, (v: int64_t): Array<int64_t>[1] => [[v]]).length;`},
		{"dynamic rows", `return map(xs, (v: int64_t): Array<int64_t> => [v]).length;`},
		{"owner selection", `const a: Array<Box<int64_t>> = []; return (true ? a : a).length;`},
		{"borrow in branch", `let owner: Box<int64_t> = box(1); return (true ? input(owner) : xs).length;`},
		{"borrow in condition", `let owner = box(1); return (boxRead(owner) == 1 ? xs : xs).length;`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := helpers + `function result(): int64_t { const xs: Array<int64_t> = [1, 2]; ` + tc.body + "}"
			if out, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "cpp"}); err != nil || len(out) == 0 {
				t.Fatalf("expected C++ for valid collection operation: %v", err)
			}
		})
	}
}
