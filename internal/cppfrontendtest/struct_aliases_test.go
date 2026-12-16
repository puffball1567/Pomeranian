package cppfrontendtest

import "testing"

func TestCPPFrontendStructAliases(t *testing.T) {
	checkDecisionConditionMatrix(t, "struct_aliases", "clang++", "g++")
}

func TestCPPFrontendStructFieldAliases(t *testing.T) {
	checkDecisionConditionMatrix(t, "struct_field_aliases", "clang++", "g++")
}

func TestCPPFrontendStructAliasRejections(t *testing.T) {
	frontend := buildFrontend(t)
	const defs = `
type Cell = struct { count: int64_t; };
type Frame = struct { cell: Cell; };
type Other = struct { count: int64_t; };
function Change(v: CppRef<int64_t>): int64_t { v++; return v; }
function Write(p: CppPtr<Cell>): int64_t { p[0].count++; return p[0].count; }
function Get(): Cell { return { count: 1 }; }
`
	const setup = `function result(): int64_t {
    let frame: Frame = { cell: { count: 1 } };
    const p: CppPtr<Frame> = addressOf(frame);
    const view: CppRef<Frame> = frame;
`
	for name, body := range map[string]string{
		"mutable temporary field":  "let a: CppRef<int64_t> = Get().count; return a;",
		"mutable nested field":     "let a: CppRef<int64_t> = view.cell.count; return a;",
		"nested readonly pointer":  "const q: CppPtr<int64_t> = addressOf(view.cell.count); q[0]++; return 0;",
		"field type mismatch":      "let a: CppRef<uint64_t> = frame.cell.count; return 0;",
		"invalid local projection": "const q: CppPtr<Cell> = addressOf(p[1].cell); return 0;",
		"const field":              "return Change(view.cell.count);",
		"const address":            "return Write(addressOf(view.cell));",
		"temporary root":           "return Change(Get().count);",
		"temporary address":        "return Write(addressOf(Get()));",
		"missing field":            "return Change(frame.cell.missing);",
		"nominal mismatch":         "let other: Other = {}; return Write(addressOf(other));",
		"direct pointer member":    "p.cell.count++; return 0;",
		"implicit projection":      "return Change(p.cell.count);",
		"nonzero store":            "p[1].cell.count = 1; return 0;",
		"nonzero argument":         "return Change(p[1].cell.count);",
		"implicit address":         "return Write(frame.cell);",
		"lost const":               "let a: CppRef<Frame> = view; return a.cell.count;",
		"nested const pointer":     "const q: CppPtr<Frame> = addressOf(view); q[0].cell.count++; return 0;",
	} {
		t.Run(name, func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, defs+setup+body+"}")
			if err == nil || len(out) != 0 || diagnostic == "" {
				t.Fatalf("expected invalid struct projection to be rejected: %v %s", err, diagnostic)
			}
		})
	}
}
