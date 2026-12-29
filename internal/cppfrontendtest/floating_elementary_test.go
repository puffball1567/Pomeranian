package cppfrontendtest

import (
	"bytes"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendFloatingElementaryFunctions(t *testing.T) {
	operations := []string{"sqrt", "cbrt", "sin", "cos", "tan", "asin", "acos", "atan",
		"sinh", "cosh", "tanh", "asinh", "acosh", "atanh", "exp", "exp2", "expm1", "log", "log2", "log10", "log1p"}
	var source, input, main strings.Builder
	source.WriteString("import * as console from \"std/console\";\n")
	widths := []int{32, 64}
	arguments := []float64{0, math.Copysign(0, -1), math.SmallestNonzeroFloat64, math.SmallestNonzeroFloat32,
		-2, -1, -0.5, 0.125, 0.5, 1, 2, 10, 100, 710, -710, math.Inf(1), math.Inf(-1), math.NaN()}
	for _, width := range widths {
		unsigned := fmt.Sprintf("uint%d", width)
		floating := fmt.Sprintf("float%d", width)
		var runtimeFields []string
		for _, operation := range operations {
			runtimeFields = append(runtimeFields, fmt.Sprintf("PrintBits%d(%s(v))", width, operation))
		}
		canonical := uint64(0x7ff8000000000000)
		if width == 32 {
			canonical = 0x7fc00000
		}
		fmt.Fprintf(&source, "function PrintBits%d(v:%s):%s{return isNaN(v)?%s(%d):bitCast<%s>(v);}\n",
			width, floating, unsigned, unsigned, canonical, unsigned)
		fmt.Fprintf(&source, "function Dynamic%d(v:%s):void{console.log(%s);}\n",
			width, floating, strings.Join(runtimeFields, ","))
		for i, argument := range arguments {
			bits := math.Float64bits(argument)
			if width == 32 {
				bits = uint64(math.Float32bits(float32(argument)))
			}
			name := fmt.Sprintf("Input%d_%d", width, i)
			fmt.Fprintf(&source, "const %s:%s=bitCast<%s>(%s(%d));\n", name, floating, floating, unsigned, bits)
			var fields []string
			for j, operation := range operations {
				result := fmt.Sprintf("Result%d_%d_%d", width, i, j)
				field := fmt.Sprintf("Bits%d_%d_%d", width, i, j)
				fmt.Fprintf(&source, "const %s:%s=%s(%s);\n", result, floating, operation, name)
				fmt.Fprintf(&source, "const %s:%s=isNaN(%s)?%s(%d):bitCast<%s>(%s);\n",
					field, unsigned, result, unsigned, canonical, unsigned, result)
				fields = append(fields, field)
			}
			fmt.Fprintf(&main, "console.log(%s);\n", strings.Join(fields, ","))
			fmt.Fprintln(&input, width, bits)
		}
	}
	source.WriteString("function main():void{\n" + main.String() + "}\n")
	module := standardTextModule(t, map[string]string{"main.pome": source.String()}, "main.pome", sourcecompiler.Options{})
	transport, _, err := kir.Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	if count := bytes.Count(transport, []byte(`"op": "float-math"`)); count != len(widths)*len(operations) {
		t.Fatalf("expected floating operations only in runtime functions, got %d", count)
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	symbols := make(map[string]string, len(module.Functions))
	for _, function := range module.Functions {
		symbols[function.Name] = function.Symbol
	}
	for _, name := range []string{"main", "Dynamic32", "Dynamic64"} {
		if symbols[name] == "" {
			t.Fatalf("missing function %s", name)
		}
	}
	// Read unchecked input bits in the native driver so a C++ optimizer
	// cannot precompute the runtime calls from source literals.
	cpp = fmt.Appendf(cpp, `
#include <iostream>
int main() {
  %s();
  unsigned width = 0;
  std::uint64_t bits = 0;
  while (std::cin >> width >> bits) {
    if (width == 32) %s(std::bit_cast<float>(static_cast<std::uint32_t>(bits)));
    else if (width == 64) %s(std::bit_cast<double>(bits));
    else return 1;
  }
}
`, symbols["main"], symbols["Dynamic32"], symbols["Dynamic64"])
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, "testdata/floating_elementary_reference.cpp", reference)
	referenceRows := input.String()
	want := runBinaryConsoleFixture(t, reference, strings.NewReader(referenceRows+referenceRows), nil)
	rows := len(widths) * len(arguments) * 2
	if bytes.Count(want, []byte("\n")) != rows {
		t.Fatal("C++ reference omitted rows")
	}
	checkMapNativeModes(t, cpp, referenceRows, string(want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows and %d elementary-function results against handwritten C++ per mode", rows, rows*len(operations))
}

func TestCPPFrontendFloatingElementaryRejectionsAndShadowing(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		"const Value:float32=sin(float64(0));",
		"const Value:float32=log();",
		"const Value:float64=exp(float64(0),float64(1));",
		"const Value:float64=sin<float64>(float64(0));",
		"const Value:float64=sin(float64(0));function sin(x:float64):float64{return x;}",
		"function Wrong(n:string):float64{return sqrt(n);}",
		"function Wrong(n:int32):int32{return abs(n);}",
	} {
		if out, diagnostic, err := invoke(t, frontend, source+"function result():int64{return 0;}"); err == nil || len(out) != 0 || diagnostic == "" {
			t.Fatalf("invalid operation accepted: %s", source)
		}
	}
	const shadowed = `function sin(x:int64):int64{return x+1;}function result():int64{return sin(41);}`
	data, diagnostic, err := invoke(t, frontend, shadowed)
	if err != nil {
		t.Fatalf("shadowed call rejected: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, cpp, "", "42\n", []string{"O2"})
}
