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

// Member names are deliberately out of alphabetical order. A C declaration
// in canonical name order would move total, flags and tail.
var (
	cabiTestFlags  = NativeStructType("m1/Flags", []RecordField{{Name: "offset", Type: TypeI16}, {Name: "enabled", Type: TypeBool}})
	cabiTestPacket = NativeStructType("m1/Packet", []RecordField{
		{Name: "total", Type: TypeU32}, {Name: "flags", Type: cabiTestFlags},
		{Name: "tail", Type: TypeU8}, {Name: "lanes", Type: ArrayType(2, ArrayType(3, TypeI8))},
	})
)

func cabiStructLibrary() Module {
	packet := Expression{Op: "variable", Type: cabiTestPacket, Name: "packet"}
	read := func(name string, typ Type) Expression {
		return Expression{Op: "native-struct-read", Type: typ, Name: name, Arguments: []Expression{packet}}
	}
	flags := read("flags", cabiTestFlags)
	enabled := Expression{Op: "native-struct-read", Type: TypeBool, Name: "enabled", Arguments: []Expression{flags}}
	total := Expression{Op: "binary", Type: TypeU32, Operator: "+", Arguments: []Expression{
		read("total", TypeU32), {Op: "convert", Type: TypeU32, Target: string(TypeU32), Arguments: []Expression{{Op: "variable", Type: TypeU16, Name: "extra"}}}}}
	toggled := Expression{Op: "native-struct-new", Type: cabiTestFlags, Fields: []string{"offset", "enabled"}, Arguments: []Expression{
		{Op: "native-struct-read", Type: TypeI16, Name: "offset", Arguments: []Expression{flags}},
		{Op: "unary", Type: TypeBool, Operator: "!", Arguments: []Expression{enabled}}}}
	result := Expression{Op: "native-struct-new", Type: cabiTestPacket, Fields: []string{"total", "flags", "tail"},
		Arguments: []Expression{total, toggled, read("tail", TypeU8)}}
	inspect := Expression{Op: "binary", Type: TypeBool, Operator: "&&", Arguments: []Expression{enabled, {Op: "variable", Type: TypeBool, Name: "permit"}}}
	return Module{Version: Version, Name: "sample", Library: true, Memory: MemoryHosted,
		Exports: []Export{{Name: "Tune", Symbol: "tune"}, {Name: "Inspect", Symbol: "inspect"}},
		Functions: []Function{
			{Name: "Tune", Symbol: "tune", ExportC: true, ExportSymbol: "Tune", Result: cabiTestPacket,
				Parameters: []Value{{Name: "packet", Type: cabiTestPacket}, {Name: "extra", Type: TypeU16}},
				Body:       []Statement{ownedReturn(result)}},
			{Name: "Inspect", Symbol: "inspect", ExportC: true, ExportSymbol: "Inspect", Result: TypeBool,
				Parameters: []Value{{Name: "packet", Type: cabiTestPacket}, {Name: "permit", Type: TypeBool}},
				Body:       []Statement{ownedReturn(inspect)}},
		}}
}

func TestCABIStructDeclarationOrder(t *testing.T) {
	header, err := EmitCABIHeader(cabiStructLibrary())
	if err != nil {
		t.Fatal(err)
	}
	text := string(header)
	for _, want := range []string{
		"typedef struct Flags {\n  int16_t offset;\n  bool enabled;\n} Flags;\n",
		"typedef struct Packet {\n  uint32_t total;\n  Flags flags;\n  uint8_t tail;\n  int8_t lanes[2][3];\n} Packet;\n",
		"typedef Packet kir_cabi_Tune_parameter0;\n", "typedef Packet kir_cabi_Tune_result;\n",
		"bool Inspect(kir_cabi_Inspect_parameter0 p0, bool p1)",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("header lacks %q:\n%s", want, text)
		}
	}
	if strings.Index(text, "struct Flags {") > strings.Index(text, "struct Packet {") {
		t.Fatal("a nested struct must be declared before its container")
	}
}

func TestCABIStructRejections(t *testing.T) {
	record := RecordType([]RecordField{{Name: "value", Type: TypeU8}})
	aligned := Type("native-struct:m1/Packet:align=16,0:" + `[{"name":"value","type":"u8"}]`)
	other := NativeStructType("m2/Packet", []RecordField{{Name: "other", Type: TypeU8}})
	enum := NativeEnumType("api.hpp", "api::Mode", TypeU8)
	for _, tc := range []struct {
		name string
		edit func(*Module)
		want string
	}{
		{"structural record", func(m *Module) { m.Functions[1].Parameters[0].Type = record }, "nominal struct"},
		{"structural result", func(m *Module) {
			m.Functions[1].Result = record
			m.Functions[1].Body = nil
		}, "nominal struct"},
		{"explicit alignment", func(m *Module) { m.Functions[1].Parameters[0].Type = aligned }, "public scalar"},
		{"enum member", func(m *Module) {
			m.Functions[1].Parameters[0].Type = NativeStructType("m1/Moded", []RecordField{{Name: "mode", Type: enum}})
		}, "C ABI"},
		{"application", func(m *Module) { m.Library, m.Exports = false, nil }, "C ABI library"},
		{"duplicate name", func(m *Module) {
			m.Exports = append(m.Exports, Export{Name: "Other", Symbol: "other"})
			m.Functions = append(m.Functions, Function{Name: "Other", Symbol: "other", ExportC: true, ExportSymbol: "Other",
				Result: TypeVoid, Parameters: []Value{{Name: "value", Type: other}}})
		}, "two distinct struct"},
		{"symbol conflict", func(m *Module) {
			m.Functions[1].ExportSymbol, m.Exports[1].Name = "Packet", "Packet"
		}, "conflicts with a struct"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := cabiStructLibrary()
			tc.edit(&m)
			if err := Validate(m); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
}

// A separately written C11 client declares the expected struct in source
// order and checks the generated header's layout and the exported values.
const cabiStructClient = `#include "api.h"
#include <stddef.h>
#include <stdio.h>

typedef struct { int16_t offset; _Bool enabled; } ref_flags;
typedef struct { uint32_t total; ref_flags flags; uint8_t tail; int8_t lanes[2][3]; } ref_packet;

_Static_assert(sizeof(Packet) == sizeof(ref_packet), "packet size");
_Static_assert(_Alignof(Packet) == _Alignof(ref_packet), "packet alignment");
_Static_assert(offsetof(Packet, total) == offsetof(ref_packet, total), "total offset");
_Static_assert(offsetof(Packet, flags) == offsetof(ref_packet, flags), "flags offset");
_Static_assert(offsetof(Packet, tail) == offsetof(ref_packet, tail), "tail offset");
_Static_assert(offsetof(Packet, lanes) == offsetof(ref_packet, lanes), "lanes offset");
_Static_assert(offsetof(Packet, flags.enabled) == offsetof(ref_packet, flags.enabled), "nested offset");
_Static_assert(offsetof(Packet, total) < offsetof(Packet, flags) && offsetof(Packet, flags) < offsetof(Packet, tail), "declaration order");
_Static_assert(sizeof(((Packet *)0)->flags.enabled) == sizeof(_Bool), "bool size");

int main(void) {
    unsigned checked = 0;
    for (unsigned byte = 0; byte < 256; ++byte) {
        const Packet input = {.total = 0xffffff00u + byte, .flags = {.offset = (int16_t)(byte - 128), .enabled = byte & 1},
                              .tail = (uint8_t)byte, .lanes = {{1, 2, 3}, {4, 5, 6}}};
        const Packet output = Tune(input, 300);
        if (output.total != (uint32_t)(0xffffff00u + byte + 300u) || output.flags.offset != input.flags.offset ||
            output.flags.enabled != !(byte & 1) || output.tail != input.tail || output.lanes[1][2] != 0) return 1;
        if (Inspect(input, true) != (_Bool)(byte & 1) || Inspect(input, false) || Inspect(output, 2) != !(byte & 1)) return 2;
        ++checked;
    }
    printf("%u\n", checked);
    return 0;
}
`

func TestCABIStructNativeClient(t *testing.T) {
	t.Setenv("ASAN_OPTIONS", "detect_leaks=0:halt_on_error=1")
	for _, tool := range []string{"clang", "clang++"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is unavailable", tool)
		}
	}
	m := cabiStructLibrary()
	header, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	artifact, err := EmitLibrary(m, BackendCPP, "sample")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range map[string][]byte{
		"api.h": header, "api.cpp": append([]byte("#include \"api.h\"\n"), artifact.Source...), "client.c": []byte(cabiStructClient),
	} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	checkGeneratedCPPTestKoichiroFlags(t, []string{"-I" + dir}, filepath.Join(dir, "api.cpp"))
	checkGeneratedCPPTestKoichiroFlags(t, []string{"-x", "c", "-std=c11", "-I" + dir}, filepath.Join(dir, "client.c"))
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
		run("clang", "-std=c11", opt, "-Wall", "-Wextra", "-Werror", "-fno-pie", "-c", "client.c", "-o", "client.o")
		run("clang++", "-std=c++20", opt, "-Wall", "-Wextra", "-Werror", "-fsanitize=address,undefined", "-fno-sanitize-recover=all",
			"-fno-pie", "-c", "api.cpp", "-o", "api.o")
		run("clang++", "-fsanitize=address,undefined", "-no-pie", "api.o", "client.o", "-o", "client")
		if got := run(filepath.Join(dir, "client")); got != "256\n" {
			t.Fatalf("client output at %s: %q", opt, got)
		}
	}
}
