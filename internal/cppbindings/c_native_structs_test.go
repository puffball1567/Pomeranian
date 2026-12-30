package cppbindings

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
	"github.com/puffball1567/pomeranian/testsupport/koichirotest"
)

const nativeStructTestHeader = `#include <stdbool.h>
#include <stdint.h>
typedef struct Point { int16_t y; int16_t x; } Point;
#pragma pack(push, 1)
typedef struct Reading {
  uint8_t tag;
  int32_t delta : 5;
  uint32_t channel : 5;
  bool enabled : 1;
  uint32_t : 0;
  uint64_t total;
  Point origin;
  uint8_t lanes[2][3];
} Reading;
#pragma pack(pop)
typedef struct Promoted { struct { int32_t inner; }; int32_t outer; } Promoted;
enum Mode { MODE_A, MODE_B };
typedef struct Moded { enum Mode mode; } Moded;
typedef struct Tagged { struct Inner { int32_t v; } inner; } Tagged;
typedef struct Enumed { enum Level { LEVEL_LOW } level; } Enumed;
Reading adjust(Reading value, uint32_t step);
Promoted promote(Promoted value);
Moded mode(Moded value);
Tagged tagged(Tagged value);
Enumed enumed(Enumed value);
`

func nativeStructDiscovery(t *testing.T, names []string, native ...string) (cLibrary, error) {
	t.Helper()
	checker, selected := os.LookupEnv("KIR_KOICHIRO")
	if !selected {
		path, err := filepath.Abs(filepath.Join("..", "..", "build", "koichiro-v"+koichirotest.Version, "koichiro"))
		if err != nil {
			t.Fatal(err)
		}
		checker = path
	}
	if _, err := os.Stat(checker); err != nil {
		t.Skip("the verified Koichiro build is required to read C contracts")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "telemetry.h"), []byte(nativeStructTestHeader), 0600); err != nil {
		t.Fatal(err)
	}
	header := CHeader{Name: "telemetry", Header: "telemetry.h", TrustReason: "Reviewed fixture.", NativeStructs: native}
	return discoverC(context.Background(), header, names, DiscoveryOptions{IncludeDirs: []string{dir}, Koichiro: checker})
}

func TestCNativeStructImport(t *testing.T) {
	result, err := nativeStructDiscovery(t, []string{"Reading", "adjust"}, "Reading")
	if err != nil {
		t.Fatal(err)
	}
	reading := result.types["Reading"]
	header, symbol, widths, ok := kir.NativeStructCInfo(reading)
	if !ok || header != "pomec-c/telemetry.hpp" || symbol != "Reading" {
		t.Fatalf("Reading is not a named native C struct: %s", reading)
	}
	fields, _ := kir.NativeStructFields(reading)
	var names []string
	for _, field := range fields {
		names = append(names, field.Name)
	}
	if strings.Join(names, ",") != "tag,delta,channel,enabled,total,origin,lanes" ||
		fields[1].Type != kir.TypeI32 || fields[2].Type != kir.TypeU32 || fields[3].Type != kir.TypeBool ||
		fields[6].Type != kir.ArrayType(2, kir.ArrayType(3, kir.TypeU8)) {
		t.Fatalf("members must follow the C declaration: %+v", fields)
	}
	if want := []uint16{0, 5, 5, 1, 0, 0, 0}; len(widths) != len(want) || widths[1] != 5 || widths[2] != 5 || widths[3] != 1 || widths[0] != 0 {
		t.Fatalf("bit-field widths: %v", widths)
	}
	if _, pointSymbol, pointWidths, ok := kir.NativeStructCInfo(fields[5].Type); !ok || pointSymbol != "Point" || pointWidths != nil {
		t.Fatalf("nested struct must be a native C struct: %s", fields[5].Type)
	}
	adjust := result.functions["adjust"]
	if adjust.Result != reading || len(adjust.Parameters) != 2 || adjust.Parameters[0].Type != reading ||
		adjust.ForeignCPP.ParameterPassing[0] != "value" {
		t.Fatalf("the C struct must cross by value: %+v", adjust)
	}
	for _, text := range []string{
		"inline ::Reading call_adjust(::Reading p0, std::uint32_t p1) noexcept {",
		"return static_cast<::Reading>(::adjust(p0, p1));",
		"static_assert(sizeof(struct ::Reading) == ", "\"C record layout mismatch: offset of struct Reading.total\"",
	} {
		if !strings.Contains(result.text, text) {
			t.Fatalf("adapter lacks %q:\n%s", text, result.text)
		}
	}
	// Without the selection the same declaration keeps the projected record.
	projected, err := nativeStructDiscovery(t, []string{"Reading"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := kir.RecordInfo(projected.types["Reading"]); !ok {
		t.Fatalf("an unselected struct must keep the record projection: %s", projected.types["Reading"])
	}
}

func TestCNativeStructRejections(t *testing.T) {
	for _, tc := range []struct {
		names  []string
		native []string
		want   string
	}{
		{[]string{"promote"}, []string{"Promoted"}, "anonymous members"},
		{[]string{"mode"}, []string{"Moded"}, "scalar, struct and fixed array"},
		{[]string{"adjust"}, []string{"Reading", "Reading"}, "distinct C identifier"},
		{[]string{"adjust"}, []string{"struct Reading"}, "distinct C identifier"},
		{[]string{"tagged"}, nil, "declares nested type struct Inner"},
		{[]string{"enumed"}, nil, "declares nested type enum Level"},
	} {
		if _, err := nativeStructDiscovery(t, tc.names, tc.native...); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%v with %v: got %v, want %q", tc.names, tc.native, err, tc.want)
		}
	}
}
