package cppfrontendtest

import (
	"bytes"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendPostfixFixedArrays(t *testing.T) {
	const source = `
const Width: int64 = 1 + 2;
type Row = uint16[Width];
type Grid = uint16[2][Width];
function copy<T extends number>(values: T[2]): T[2] { return values; }
function second(grid: Grid): Row { return grid[1]; }
function result(): uint64 {
  const grid: uint16[2][Width] = [[1, 2, 3], [4, 5, 6]];
  const row = second(grid);
  const pair = copy<uint16>([row[0], row[2]]);
  return uint64(pair[0] * uint16(10) + pair[1]);
}
`
	legacy := strings.NewReplacer(
		"uint16[2][Width]", "[2][Width]uint16",
		"uint16[Width]", "[Width]uint16",
		"T[2]", "[2]T",
	).Replace(source)
	frontend := buildFrontend(t)
	raw, diagnostics, err := invoke(t, frontend, source)
	if err != nil {
		t.Fatalf("postfix array types: %v\n%s", err, diagnostics)
	}
	original, diagnostics, err := invoke(t, frontend, legacy)
	if err != nil || !bytes.Equal(raw, original) {
		t.Fatalf("equivalent prefix and postfix types must lower identically: %v\n%s", err, diagnostics)
	}
	module, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", "46\n", []string{"O0", "O2"})
}
