package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendIndexedAliases(t *testing.T) {
	checkDecisionConditionMatrix(t, "indexed_aliases", "clang++", "g++")
}

func TestCPPFrontendIndexedCArrayAliases(t *testing.T) {
	checkDecisionConditionMatrix(t, "indexed_c_array_aliases", "clang++", "g++")
}

func TestCPPFrontendIndexedAliasRejections(t *testing.T) {
	const prefix = `
type Packet = struct { grid: int64_t[2][3]; };
function Update(row: CArrayRRef<int64_t[3]>): int64_t { row[0]++; return row[0]; }
function result(): int64_t {
    let packet: Packet = {};
    const frozen: Packet = {};
    let grid: int64_t[2][3] = [[1,2,3], [4,5,6]];
    let index = 0;
    const p: CArrayPtr<int64_t[3]> = addressOf(packet.grid[0]);
`
	frontend := buildFrontend(t)
	for name, tc := range map[string]struct{ source, reason string }{
		"missing move":         {"return Update(packet.grid[index]);", "requires move"},
		"const argument":       {"return Update(move(frozen.grid[index]));", "writable storage"},
		"const local":          {"let r: CArrayRRef<int64_t[3]> = move(frozen.grid[index]); return 0;", "const value"},
		"wrong representation": {"return Update(move(grid[index]));", "exact type"},
		"wrong extent":         {"let r: CArrayRRef<int64_t[2]> = move(packet.grid[index]); return 0;", "exact type"},
		"wrong rank":           {"return Update(move(packet.grid));", "exact type"},
		"temporary":            {"return Update(move([1,2,3]));", "named storage"},
		"pointer arithmetic":   {"return Update(move(p[index]));", "literal index 0"},
		"boolean row":          {"return Update(move(packet.grid[index == 0]));", "integer"},
		"out of range column":  {"let r: CppRef<int64_t> = packet.grid[index][3]; return 0;", "out of bounds"},
		"empty array":          {"let empty: int64_t[0] = []; let r: CppRef<int64_t> = empty[index]; return 0;", "nonempty"},
		"const write":          {"const r: CArrayRRef<int64_t[3]> = move(packet.grid[index]); r[0]++; return 0;", "mutable"},
	} {
		t.Run(name, func(t *testing.T) {
			out, diag, err := invoke(t, frontend, prefix+tc.source+"}")
			if err == nil || len(out) != 0 || !strings.Contains(diag, tc.reason) {
				t.Fatalf("want %q, got %v %s", tc.reason, err, diag)
			}
		})
	}
}
