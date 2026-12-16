package cppfrontendtest

import (
	"strings"
	"testing"
)

// Six consecutive values select all pairs of row and column indices.
// Repeat at both ends of the unsigned range to catch signed index coercions.
func checkLifetimeMatrix(t *testing.T, fixture string) {
	t.Helper()
	dir, module := loadDecisionFixture(t, fixture)
	var patterns []uint64
	for i := uint64(0); i < 6; i++ {
		patterns = append(patterns, i, ^i)
	}
	checkDecisionPatterns(t, dir, module, nil, patterns, "clang++", "g++")
}

func TestCPPFrontendLocalAliasTemporaries(t *testing.T) {
	checkLifetimeMatrix(t, "reference_temporaries")
}

func TestCPPFrontendLocalAliasTemporaryMembers(t *testing.T) {
	checkLifetimeMatrix(t, "temporary_members")
}

func TestCPPFrontendLocalAliasTemporaryRejections(t *testing.T) {
	const prefix = `
type Cell = struct { count: int64_t; };
type Frame = struct { cell: Cell; grid: int64_t[2][3]; };
function Make(): Frame { return {}; }
function Row(): int64_t[3] { return [1,2,3]; }
function Number(): int64_t { return 3; }
function Change(n: CppRef<int64_t>): int64_t { n++; return n; }
function result(): int64_t {
    let x = 3;
    let frame: Frame = {};
`
	frontend := buildFrontend(t)
	for name, tc := range map[string]struct{ source, reason string }{
		"mutable scalar":              {"let r: CppRef<int64_t> = Number(); return r;", "named storage"},
		"mutable struct":              {"let r: CppRef<Frame> = Make(); return 0;", "named storage"},
		"mutable member":              {"let r: CppRef<Cell> = Make().cell; return 0;", "named storage"},
		"mutable inline row":          {"let r: CArrayRef<int64_t[3]> = Make().grid[1]; return 0;", "named storage"},
		"pointer":                     {"const p: CppPtr<int64_t> = addressOf(Number()); return 0;", "named storage"},
		"pointer to member":           {"const p: CppPtr<int64_t> = addressOf(Make().cell.count); return 0;", "named storage"},
		"move temporary":              {"let r: CppRRef<int64_t> = move(Number()); return r;", "named storage"},
		"move member of temporary":    {"let r: CppRRef<Cell> = move(Make().cell); return 0;", "named storage"},
		"missing move":                {"let r: CppRRef<int64_t> = frame.cell.count; return r;", "requires move"},
		"explicit move of const":      {"const n: CppRef<int64_t> = Number(); let r: CppRRef<int64_t> = move(n); return 0;", "const value"},
		"wrong width":                 {"const r: CppRef<int16_t> = Number(); return 0;", "exact type"},
		"wrong member":                {"const r: CppRef<uint64_t> = Make().cell.count; return 0;", "exact type"},
		"out of range":                {"let r: CppRRef<int64_t> = Make().grid[0][3]; return 0;", "out of bounds"},
		"temporary std array element": {"const r: CppRef<int64_t> = Row()[0]; return r;", "temporary value"},
		"array representation":        {"const r: CppRef<int64_t[3]> = Make().grid[0]; return 0;", "representation"},
		"c array from literal":        {"let r: CArrayRRef<int64_t[3]> = [1,2,3]; return 0;", "representation"},
		"const forwarded writable":    {"const n: CppRef<int64_t> = Number(); return Change(n);", "writable storage"},
		"const array write":           {"const a: CArrayRef<int64_t[3]> = Make().grid[0]; a[1]++; return 0;", "mutable"},
		"expired":                     {"{ const r: CppRef<int64_t> = Number(); } return r;", "unknown"},
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, prefix+tc.source+"}")
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.reason) {
				t.Fatalf("want %q, got %v %s", tc.reason, err, diag)
			}
		})
	}
}

func TestCPPFrontendLocalAliasIndexOrder(t *testing.T) {
	checkLifetimeMatrix(t, "temporary_index_order")
}
