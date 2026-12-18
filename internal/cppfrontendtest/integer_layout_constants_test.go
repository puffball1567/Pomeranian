package cppfrontendtest

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendIntegerLayoutConstants(t *testing.T) {
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, "testdata/integer_layout_constants_reference.cpp", reference)
	for _, test := range []struct {
		name  string
		cases []integerLayoutConstantCase
	}{
		{"Alignment", constantAlignmentCases()},
		{"IntegerConversion", constantIntegerConversionCases()},
		{"FloatingConversion", constantFloatingConversionCases()},
	} {
		t.Run(test.name, func(t *testing.T) {
			checkIntegerLayoutConstants(t, reference, test.cases)
		})
	}
}

func checkIntegerLayoutConstants(t *testing.T, reference string, cases []integerLayoutConstantCase) {
	t.Helper()
	var source, body, input strings.Builder
	source.WriteString("import * as console from \"std/console\";\n")
	for i, row := range cases {
		fmt.Fprintln(&input, row.input)
		var fields []string
		for j, value := range row.values {
			name := fmt.Sprintf("Value%d_%d", i, j)
			typ := value.typ
			if value.checked {
				typ = "{ok:boolean,value:" + typ + "}"
				fields = append(fields, name+".ok", name+".value")
			} else {
				fields = append(fields, name)
			}
			fmt.Fprintf(&source, "const %s:%s=%s;\n", name, typ, value.expression)
		}
		fmt.Fprintf(&body, "console.log(%s);\n", strings.Join(fields, ","))
	}
	fmt.Fprintf(&source, "function main():void {\n%s}\n", body.String())
	module := standardTextModule(t, map[string]string{"main.kirsrc": source.String()}, "main.kirsrc", sourcecompiler.Options{})
	encoded, _, err := kir.Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, opcode := range []string{
		"integer-bit-ceil-checked", "integer-align-up", "integer-align-down", "integer-is-aligned",
		"integer-convert-checked", "integer-convert-saturating", "float-to-integer",
	} {
		if bytes.Contains(encoded, []byte(`"op":"`+opcode+`"`)) {
			t.Fatalf("module constant retained runtime opcode %s", opcode)
		}
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(input.String()), &diagnostic)
	stderr := diagnostic.String()
	if bytes.Count(output, []byte{'\n'}) != len(cases) || stderr != "" {
		t.Fatalf("incomplete reference transcript: bytes %d, stderr %q", len(output), stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan", "valgrind", "lsan"})
	t.Logf("%d rows (%d bytes) matched handwritten C++", len(cases), len(output))
}
