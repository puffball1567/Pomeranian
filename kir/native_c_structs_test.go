package kir

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The header is the only definition of the layout. Member order is not
// alphabetical, the record is packed, and it contains bit-fields, a nested
// struct and a fixed array.
const nativeCStructHeader = `#ifndef TELEMETRY_H
#define TELEMETRY_H
#include <stdbool.h>
#include <stdint.h>
typedef struct Point { int16_t y; int16_t x; } Point;
typedef struct __attribute__((packed)) Reading {
  uint8_t tag;
  int32_t delta : 5;
  uint32_t channel : 5;
  bool enabled : 1;
  uint32_t : 0;
  uint64_t total;
  Point origin;
  uint8_t lanes[3];
} Reading;
Reading adjust(Reading value, uint32_t step);
#endif
`

const nativeCStructImplementation = `#include "telemetry.h"
Reading adjust(Reading value, uint32_t step) {
  value.channel += step;
  value.delta = value.delta - 3;
  value.enabled = !value.enabled;
  value.total += step;
  value.origin.x += 1;
  value.lanes[2] = (uint8_t)(value.lanes[2] + step);
  return value;
}
`

// The adapter has the form generated for C imports: it receives and returns
// the declared C type by value.
const nativeCStructAdapter = `extern "C" {
#include "telemetry.h"
}
namespace pomec_c_telemetry {
inline ::Reading call_adjust(::Reading p0, std::uint32_t p1) noexcept { return ::adjust(p0, p1); }
}
`

var (
	nativeCPoint   = NativeStructCType("Point", "telemetry_adapter.hpp", "Point", []RecordField{{Name: "y", Type: TypeI16}, {Name: "x", Type: TypeI16}}, nil)
	nativeCReading = NativeStructCType("Reading", "telemetry_adapter.hpp", "Reading", []RecordField{
		{Name: "tag", Type: TypeU8}, {Name: "delta", Type: TypeI32}, {Name: "channel", Type: TypeU32},
		{Name: "enabled", Type: TypeBool}, {Name: "total", Type: TypeU64}, {Name: "origin", Type: nativeCPoint},
		{Name: "lanes", Type: ArrayType(3, TypeU8)},
	}, []uint16{0, 5, 5, 1, 0, 0, 0})
)

func nativeCStructModule() Module {
	reading := Expression{Op: "variable", Type: nativeCReading, Name: "reading"}
	read := func(receiver Expression, name string, typ Type) Expression {
		return Expression{Op: "native-struct-read", Type: typ, Name: name, Arguments: []Expression{receiver}}
	}
	widen := func(e Expression) Expression {
		return Expression{Op: "convert", Type: TypeI64, Target: string(TypeI64), Arguments: []Expression{e}}
	}
	constant := func(typ Type, value string) Expression { return Expression{Op: "constant", Type: typ, Value: value} }
	initial := Expression{Op: "native-struct-new", Type: nativeCReading,
		Fields: []string{"tag", "delta", "channel", "enabled", "total", "origin", "lanes"},
		Arguments: []Expression{constant(TypeU8, "7"), constant(TypeI32, "-14"), constant(TypeU32, "97"), constant(TypeBool, "true"),
			constant(TypeU64, "1000"),
			{Op: "native-struct-new", Type: nativeCPoint, Fields: []string{"y", "x"}, Arguments: []Expression{constant(TypeI16, "-2"), constant(TypeI16, "40")}},
			{Op: "native-struct-array-init", Type: ArrayType(3, TypeU8), Arguments: []Expression{constant(TypeU8, "1"), constant(TypeU8, "2"), constant(TypeU8, "250")}}}}
	adjusted := Expression{Op: "call", Target: "c_adjust", Type: nativeCReading, Arguments: []Expression{reading, constant(TypeU32, "40")}}
	result := Expression{Op: "variable", Type: nativeCReading, Name: "result"}
	sum := func(values ...Expression) Expression {
		total := values[0]
		for _, value := range values[1:] {
			total = Expression{Op: "binary", Type: TypeI64, Operator: "+", Arguments: []Expression{total, value}}
		}
		return total
	}
	scale := func(e Expression, factor string) Expression {
		return Expression{Op: "binary", Type: TypeI64, Operator: "*", Arguments: []Expression{e, constant(TypeI64, factor)}}
	}
	lanes := Expression{Op: "native-struct-array-read", Type: TypeU8, Name: "lanes", Arguments: []Expression{result, constant(TypeI64, "2")}}
	// channel: (97 mod 32) + 40 = 41 mod 32 = 9; delta: -14 - 3 = -17 wraps to 15 in five bits.
	value := sum(widen(read(result, "channel", TypeU32)), scale(widen(read(result, "delta", TypeI32)), "100"),
		scale(widen(read(read(result, "origin", nativeCPoint), "x", TypeI16)), "100000"),
		widen(read(result, "total", TypeU64)), widen(lanes))
	// The adapter toggles the one-bit boolean, so a true result is an error.
	enabledRead := read(result, "enabled", TypeBool)
	failure := constant(TypeI64, "-1")
	write := Expression{Op: "native-struct-write", Type: TypeVoid, Name: "channel", Arguments: []Expression{reading, constant(TypeU32, "97")}}
	return Module{Version: Version, Name: "telemetry", Entry: "result", Memory: MemoryHosted, Functions: []Function{
		{Name: "c_adjust", Symbol: "c_adjust", Result: nativeCReading,
			Parameters: []Value{{Name: "p0", Type: nativeCReading, Ownership: OwnershipValue}, {Name: "p1", Type: TypeU32, Ownership: OwnershipValue}},
			ForeignCPP: &ForeignCPP{ObjectOperation: CFunctionOperation, Header: "telemetry_adapter.hpp", Symbol: "pomec_c_telemetry::call_adjust",
				Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Handwritten C fixture.",
				ParameterPassing: []string{"value", "value"}}},
		{Name: "result", Symbol: "result", Result: TypeI64, ExportC: true, Body: []Statement{
			{Op: "declare", Name: "reading", Type: nativeCReading, Value: &initial},
			{Op: "discard", Value: &write},
			{Op: "declare", Name: "result", Type: nativeCReading, Value: &adjusted},
			{Op: "if", Condition: &enabledRead, Then: []Statement{{Op: "return", Value: &failure}}},
			{Op: "return", Value: &value},
		}},
	}}
}

func TestNativeCStructEncoding(t *testing.T) {
	header, symbol, widths, ok := NativeStructCInfo(nativeCReading)
	if !ok || header != "telemetry_adapter.hpp" || symbol != "Reading" || len(widths) != 7 || widths[1] != 5 {
		t.Fatalf("C native struct metadata: %q %q %v %v", header, symbol, widths, ok)
	}
	if fields, ok := NativeStructFields(nativeCReading); !ok || fields[0].Name != "tag" || fields[6].Name != "lanes" {
		t.Fatal("C native struct must keep declaration order")
	}
	if cppType(nativeCReading) != "::Reading" {
		t.Fatalf("C++ spelling: %s", cppType(nativeCReading))
	}
	// The same name from another header is a distinct type.
	other := NativeStructCType("Point", "other_adapter.hpp", "Point", []RecordField{{Name: "y", Type: TypeI16}, {Name: "x", Type: TypeI16}}, nil)
	if other == nativeCPoint || !isNativeStruct(other) {
		t.Fatal("C native structs from different headers must stay distinct")
	}
	fields := []RecordField{{Name: "flag", Type: TypeBool}, {Name: "level", Type: TypeU8}, {Name: "ratio", Type: TypeF32}}
	for _, invalid := range [][]uint16{{2, 0, 0}, {0, 9, 0}, {0, 0, 1}, {0, 0, 0}, {1}} {
		if isNativeStruct(NativeStructCType("Bad", "api.hpp", "Bad", fields, invalid)) {
			t.Fatalf("accepted bit widths %v", invalid)
		}
	}
	if isNativeStruct(NativeStructCType("Bad", "../api.hpp", "Bad", fields, nil)) || isNativeStruct(NativeStructCType("Bad", "api.hpp", "a b", fields, nil)) {
		t.Fatal("accepted an invalid header or symbol")
	}
	if cABIStruct(nativeCPoint) {
		t.Fatal("an imported C struct cannot be republished as a new C ABI declaration")
	}
}

func TestNativeCStructBitFieldRules(t *testing.T) {
	reading := Expression{Op: "variable", Type: nativeCReading, Name: "reading"}
	offset := layoutOffsetTerms
	if _, err := offset(nativeCReading, "channel"); err == nil || !strings.Contains(err.Error(), "bit-field") {
		t.Fatalf("offset of a bit-field: %v", err)
	}
	if _, err := offset(nativeCReading, "total"); err != nil {
		t.Fatal(err)
	}
	computed := Expression{Op: "binary", Type: TypeU32, Operator: "+", Arguments: []Expression{
		{Op: "native-struct-read", Type: TypeU32, Name: "channel", Arguments: []Expression{reading}}, {Op: "constant", Type: TypeU32, Value: "1"}}}
	update := Expression{Op: "native-struct-write", Type: TypeVoid, Name: "channel", Operator: "+", Arguments: []Expression{reading, computed}}
	if err := validateNativeStructExpression(update); err == nil || !strings.Contains(err.Error(), "bit-field") {
		t.Fatalf("staged compound update of a bit-field: %v", err)
	}
	update.Arguments[1] = Expression{Op: "constant", Type: TypeU32, Value: "1"}
	if err := validateNativeStructExpression(update); err != nil {
		t.Fatal(err)
	}
	read := Expression{Op: "native-struct-read", Type: TypeU32, Name: "channel", Arguments: []Expression{reading}}
	if _, err := emitCPPNativeStructPath(read, true, func(Expression) (string, error) { return "reading", nil }); err == nil {
		t.Fatal("a reference bound to a bit-field")
	}
}

func TestNativeCStructNativeParity(t *testing.T) {
	t.Setenv("ASAN_OPTIONS", "detect_leaks=0:halt_on_error=1")
	for _, tool := range []string{"clang", "clang++"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is unavailable", tool)
		}
	}
	m := nativeCStructModule()
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	text := string(code)
	if strings.Contains(text, "struct ::Reading") || strings.Contains(text, "kir_native_struct_") ||
		!strings.Contains(text, "#include \"telemetry_adapter.hpp\"") || !strings.Contains(text, "kir_bit_field_value(") {
		t.Fatalf("unexpected C native struct emission:\n%s", text)
	}
	dir := t.TempDir()
	reference := `#include "telemetry.h"
#include <stdio.h>
int64_t result(void);
int main(void) {
  Reading reading = {.tag = 7, .delta = -14, .channel = 97 & 31, .enabled = true, .total = 1000,
                     .origin = {.y = -2, .x = 40}, .lanes = {1, 2, 250}};
  const Reading r = adjust(reading, 40);
  const int64_t expected = r.enabled ? -1 : (int64_t)r.channel + (int64_t)r.delta * 100 +
                           (int64_t)r.origin.x * 100000 + (int64_t)r.total + r.lanes[2];
  const int64_t actual = result();
  printf("%lld %lld\n", (long long)expected, (long long)actual);
  return expected == actual ? 0 : 1;
}
`
	for name, data := range map[string]string{
		"telemetry.h": nativeCStructHeader, "telemetry.c": nativeCStructImplementation,
		"telemetry_adapter.hpp": nativeCStructAdapter, "program.cpp": text, "driver.c": reference,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkGeneratedCPPTestKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "program.cpp"))
	checkGeneratedCPPTestKoichiroFlags(t, []string{"-x", "c", "-std=c11", "-I" + dir},
		filepath.Join(dir, "telemetry.c"), filepath.Join(dir, "driver.c"))
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	run := func(name string, args ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
		return string(out)
	}
	for _, opt := range []string{"-O0", "-O2"} {
		sanitize := []string{opt, "-fno-pie", "-fsanitize=address,undefined", "-fno-sanitize-recover=all"}
		run("clang", append([]string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-c", "telemetry.c", "-o", "telemetry.o"}, sanitize...)...)
		run("clang", append([]string{"-std=c11", "-Wall", "-Wextra", "-Werror", "-c", "driver.c", "-o", "driver.o"}, sanitize...)...)
		run("clang++", append([]string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-c", "program.cpp", "-o", "program.o"}, sanitize...)...)
		run("clang++", "-fsanitize=address,undefined", "-no-pie", "program.o", "telemetry.o", "driver.o", "-o", "program")
		out := run(filepath.Join(dir, "program"))
		if fields := strings.Fields(out); len(fields) != 2 || fields[0] != fields[1] {
			t.Fatalf("C reference and generated program disagree at %s: %s", opt, out)
		}
	}
}
