package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func floatingMathConstantProgram() (program, referenceInput string, rows, resultCount int) {
	var source, input, output strings.Builder
	source.WriteString("import * as console from \"std/console\";\n")
	operations := []string{"abs(a)", "floor(a)", "ceil(a)", "trunc(a)", "round(a)",
		"copySign(a,b)", "nextAfter(a,b)", "nextUp(a)", "nextDown(a)"}
	add := func(width int, a, b uint64) {
		fmt.Fprintln(&input, width, a, b)
		names := [2]string{fmt.Sprintf("A%d", rows), fmt.Sprintf("B%d", rows)}
		for i, bits := range []uint64{a, b} {
			fmt.Fprintf(&source, "const %s:float%d=bitCast<float%d>(uint%d(%d));\n",
				names[i], width, width, width, bits)
		}
		nan := uint64(0x7ff8000000000000)
		if width == 32 {
			nan = 0x7fc00000
		}
		var columns []string
		operands := strings.NewReplacer("(a", "("+names[0], ",b", ","+names[1])
		values := fmt.Sprintf("V%d", rows)
		fmt.Fprintf(&source, "const %s:[%d]float%d=[%s];\n",
			values, len(operations), width, operands.Replace(strings.Join(operations, ",")))
		for i := range operations {
			value := fmt.Sprintf("%s[%d]", values, i)
			bits := fmt.Sprintf("Bits%d_%d", rows, i)
			fmt.Fprintf(&source, "const %s:uint%d=isNaN(%s)?uint%d(%d):bitCast<uint%d>(%s);\n",
				bits, width, value, width, nan, width, value)
			columns = append(columns, bits)
		}
		fmt.Fprintf(&output, "console.log(%s);\n", strings.Join(columns, ","))
		rows++
	}
	special := floatingClassificationInputs()[:16]
	for _, a := range special {
		for _, b := range []int{0, 1, 7, 9, 15} {
			add(32, uint64(a.narrow), uint64(special[b].narrow))
			add(64, a.wide, special[b].wide)
		}
	}
	for _, v := range floatingMathRoundingInputs() {
		add(32, uint64(v.c), uint64(v.d))
		add(64, v.a, v.b)
	}
	source.WriteString("function main():void{\n" + output.String() + "}\n")
	return source.String(), input.String(), rows, rows * len(operations)
}

func TestCPPFrontendFloatingMathConstants(t *testing.T) {
	source, input, rows, resultCount := floatingMathConstantProgram()
	module := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	assertFloatingMathFolded(t, module)
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, "testdata/floating_math_constants_reference.cpp", reference)
	want := runBinaryConsoleFixture(t, reference, strings.NewReader(input), nil)
	if bytes.Count(want, []byte("\n")) != rows {
		t.Fatal("C++ reference omitted rows")
	}
	checkMapNativeModes(t, cpp, "", string(want), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d rows, %d results against handwritten C++; all non-NaN bits compared exactly", rows, resultCount)
}

func assertFloatingMathFolded(t *testing.T, module kir.Module) {
	t.Helper()
	data, _, err := kir.Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"float-math", "float-neighbor", "float-classify"} {
		if bytes.Contains(data, []byte(`"op": "`+op+`"`)) {
			t.Fatalf("%s escaped constant folding", op)
		}
	}
}

func TestCPPFrontendFloatingMathConstantExtent(t *testing.T) {
	source, err := os.ReadFile("testdata/floating_math_constants.kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	options := sourcecompiler.Options{Freestanding: true, FreestandingMaxArrayElements: 4}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", options)
	assertFloatingMathFolded(t, module)
	if module.Memory != "" {
		t.Fatal("integer-only output requested a memory runtime")
	}
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, function := range module.Functions {
		if function.Name == "result" {
			harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", function.Symbol)
			checkMapNativeModes(t, append(cpp, harness...), "", "42\n", []string{"O2", "asan", "valgrind"})
			return
		}
	}
	t.Fatal("missing result symbol")
}

func TestCPPFrontendFloatingMathConstantRejections(t *testing.T) {
	cases := map[string]string{
		"mixed widths":      `const A:float64=nextAfter(float32(1),float64(2));`,
		"arity":             `const A:float32=copySign(float32(1));`,
		"integer abs":       `const A:int64=abs(1);`,
		"cycle":             `const A:float64=nextUp(A);`,
		"shadowed constant": `const A:float64=round(1.0);function round(x:float64):float64{return x;}`,
		"shadowed extent":   `type Row=[tryInteger<uint8>(nextUp(1.0)).value]int64;function nextUp(x:float64):float64{return x;}function use(x:Row):void{}`,
		"oversized extent":  `type Row=[tryInteger<uint64>(ceil(nextUp(4096.0))).value]int64;function use(x:Row):void{}`,
	}
	for name, source := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := generateCPPImport(t, source+`function result():int64{return 0;}`, sourcecompiler.Options{Emit: "cpp"})
			if err == nil || len(out) != 0 {
				t.Fatal("invalid constant graph accepted", err)
			}
		})
	}
}
