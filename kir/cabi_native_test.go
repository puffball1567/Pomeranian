package kir

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCABIByteConsumer(t *testing.T) {
	// Equality must compare logical booleans, including noncanonical C bytes.
	m := targetModule(TargetCommon)
	equal := Expression{Op: "binary", Type: TypeBool, Operator: "==", Arguments: []Expression{
		{Op: "variable", Type: TypeBool, Name: "a"},
		{Op: "variable", Type: TypeBool, Name: "b"},
	}}
	for _, name := range []string{"private_equal", "direct_equal"} {
		f := Function{Name: name, Symbol: name, ExportC: true, Result: TypeBool,
			Parameters: []Value{{Name: "a", Type: TypeBool}, {Name: "b", Type: TypeBool}},
			Body:       []Statement{{Op: "return", Value: &equal}}}
		if name == "private_equal" {
			f.ExportSymbol = "public_equal"
		}
		m.Functions = append(m.Functions, f)
	}
	relay := m.Functions[1]
	relay.Name, relay.Symbol, relay.ExportSymbol = "relay", "relay", "public_relay"
	relay.Body = []Statement{{Op: "return", Value: &Expression{Op: "call", Target: "private_equal", Type: TypeBool, Arguments: equal.Arguments}}}
	m.Functions = append(m.Functions, relay)
	for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		name := "add_" + string(typ)
		value := Expression{Op: "binary", Type: typ, Operator: "+", Arguments: []Expression{{Op: "variable", Type: typ, Name: "x"}, {Op: "constant", Type: typ, Value: "1"}}}
		m.Functions = append(m.Functions, Function{Name: name, Symbol: name, ExportC: true, ExportSymbol: "api_" + name,
			Parameters: []Value{{Name: "x", Type: typ}}, Result: typ, Body: []Statement{{Op: "return", Value: &value}}})
	}
	m.Functions = append(m.Functions, Function{Name: "discard", Symbol: "discard", ExportC: true, ExportSymbol: "api_discard", Result: TypeVoid})
	before, _, err := Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := EmitCABIHeader(m)
	if err != nil {
		t.Fatal(err)
	}
	code, err := EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	after, _, _ := Encode(m)
	if string(before) != string(after) {
		t.Fatal("emission mutated KIR")
	}
	dir := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("api.h", header)
	// A separately generated API deliberately reuses the module display name.
	other := targetModule(TargetCommon)
	other.Functions[0].Symbol, other.Entry = "other_internal", "other_internal"
	other.Functions[0].ExportSymbol = "other_public"
	otherHeader, err := EmitCABIHeader(other)
	if err != nil {
		t.Fatal(err)
	}
	otherCode, err := EmitCPP(other)
	if err != nil {
		t.Fatal(err)
	}
	write("other.h", otherHeader)
	write("other.cpp", otherCode)
	write("api.cpp", append([]byte("#include \"api.h\"\n#include \"api.h\"\n"), code...))
	consumer := `#include "api.h"
#include "api.h"
#include "other.h"
#include <stdio.h>
#include <inttypes.h>
int main(void) {
  if (other_public() != 1) return 2;
  unsigned sum = 0;
  for (unsigned a = 0; a < 256; ++a)
    for (unsigned b = 0; b < 256; ++b) {
      unsigned expected = (a != 0) == (b != 0);
      if (public_equal(a,b) != expected || direct_equal(a,b) != expected || public_relay(a,b) != expected) return 1;
      sum += public_equal(a,b);
    }
  printf("%u\n", sum);
  api_discard();
  /*INTEGER_CASES*/
  return 0;
}
`
	var cases strings.Builder
	for _, typ := range []Type{TypeI8, TypeI16, TypeI32, TypeI64, TypeU8, TypeU16, TypeU32, TypeU64} {
		cType, _ := cABIType(typ)
		// The signed int and wider additions are native C++ operations;
		// their maximum input overflows with undefined behavior and is
		// excluded here and in the oracle.
		skip := ""
		if typ == TypeI32 || typ == TypeI64 {
			skip = fmt.Sprintf("if ((%s)x == (%s)(UINT64_MAX >> %d)) continue; ", cType, cType, 65-cABIWidth(typ))
		}
		fmt.Fprintf(&cases, "for (unsigned i=0; i<64; ++i) { uint64_t x = UINT64_MAX >> i; %sprintf(\"%%\" PRIu64 \"\\n\", (uint64_t)api_add_%s((%s)x)); }\n", skip, typ, cType)
	}
	write("consumer.c", []byte(strings.Replace(consumer, "/*INTEGER_CASES*/", cases.String(), 1)))
	write("oracle.go", []byte(`package main
import "fmt"
func main() {
  sum := 0
  for a := 0; a < 256; a++ {
    for b := 0; b < 256; b++ {
      if (a != 0) == (b != 0) { sum++ }
    }
  }
  fmt.Println(sum)
  for i:=uint(0); i<64; i++ { x:=int8(^uint64(0)>>i); fmt.Println(uint64(x+1)) }
  for i:=uint(0); i<64; i++ { x:=int16(^uint64(0)>>i); fmt.Println(uint64(x+1)) }
  for i:=uint(0); i<64; i++ { x:=int32(^uint64(0)>>i); if x == 1<<31-1 { continue }; fmt.Println(uint64(x+1)) }
  for i:=uint(0); i<64; i++ { x:=int64(^uint64(0)>>i); if x == 1<<63-1 { continue }; fmt.Println(uint64(x+1)) }
  for i:=uint(0); i<64; i++ { x:=uint8(^uint64(0)>>i); fmt.Println(uint64(x+1)) }
  for i:=uint(0); i<64; i++ { x:=uint16(^uint64(0)>>i); fmt.Println(uint64(x+1)) }
  for i:=uint(0); i<64; i++ { x:=uint32(^uint64(0)>>i); fmt.Println(uint64(x+1)) }
  for i:=uint(0); i<64; i++ { x:=uint64(^uint64(0)>>i); fmt.Println(x+1) }
}
`))
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	runFor := func(test *testing.T, name string, args ...string) []byte {
		test.Helper()
		cmd := exec.CommandContext(ctx, name, args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			test.Fatalf("%s: %v\n%s", name, err, out)
		}
		return out
	}
	run := func(name string, args ...string) []byte { t.Helper(); return runFor(t, name, args...) }
	run("clang", "-std=c11", "-Wall", "-Wextra", "-Werror", "-c", "consumer.c", "-o", "consumer.o")
	run("go", "build", "-o", "oracle", "oracle.go")
	want := string(run(filepath.Join(dir, "oracle")))
	for _, opt := range []string{"-O0", "-O2"} {
		run("clang++", "-std=c++20", opt, "-Wall", "-Wextra", "-Werror", "-c", "api.cpp", "-o", "api.o")
		run("clang++", "-std=c++20", opt, "-c", "other.cpp", "-o", "other.o")
		run("clang++", "api.o", "other.o", "consumer.o", "-o", "consumer")
		if got := string(run(filepath.Join(dir, "consumer"))); got != want {
			t.Fatalf("C ABI output %q differs from handwritten Go %q", got, want)
		}
	}
	symbols := string(run("nm", "-g", "--defined-only", "api.o"))
	if strings.Contains(symbols, "private_equal") || !strings.Contains(symbols, "public_equal") {
		t.Fatalf("incorrect public symbol surface: %s", symbols)
	}
	run("valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--errors-for-leak-kinds=all", filepath.Join(dir, "consumer"))
	t.Run("ASanUBSan", func(t *testing.T) {
		run := func(name string, args ...string) []byte { t.Helper(); return runFor(t, name, args...) }
		t.Setenv("ASAN_OPTIONS", "detect_leaks=0:halt_on_error=1")
		run("clang++", "-std=c++20", "-O1", "-fsanitize=address,undefined", "-fno-sanitize-recover=all", "-fno-pie", "-no-pie", "api.cpp", "other.cpp", "consumer.o", "-o", "sanitized")
		if got := string(run(filepath.Join(dir, "sanitized"))); got != want {
			t.Fatalf("sanitized output differs from Go: %q", got)
		}
	})
	t.Run("LSan", func(t *testing.T) {
		run := func(name string, args ...string) []byte { t.Helper(); return runFor(t, name, args...) }
		checkNativeLSanRuntime(t, "clang++")
		t.Setenv("LSAN_OPTIONS", "exitcode=23")
		run("clang++", "-std=c++20", "-O0", "-fsanitize=leak", "-fno-pie", "-no-pie", "api.cpp", "other.cpp", "consumer.o", "-o", "lsan")
		if got := string(run(filepath.Join(dir, "lsan"))); got != want {
			t.Fatalf("LSan output differs from Go: %q", got)
		}
	})
	t.Log("65,536 byte pairs, 510 integer results across all eight widths, void wrapper, internal calls and two headers per run; handwritten Go comparison")
}

func cABIWidth(typ Type) int {
	width, _ := integerTypeWidth(typ)
	return width
}
