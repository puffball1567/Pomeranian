package cppfrontendtest

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

type integerOperationConstantRow struct {
	domain, typ, min, max, left, right string
}

func integerOperationConstantRows() []integerOperationConstantRow {
	var rows []integerOperationConstantRow
	for _, width := range []uint{8, 16, 32, 64} {
		for _, domain := range []string{"i", "u"} {
			typ := fmt.Sprintf("uint%d", width)
			minimum, maximum := "0", strconv.FormatUint(uint64(1)<<width-1, 10)
			if domain == "i" {
				typ = fmt.Sprintf("int%d", width)
				minimum = "-" + strconv.FormatUint(uint64(1)<<(width-1), 10)
				maximum = strconv.FormatUint(uint64(1)<<(width-1)-1, 10)
			}
			upper, _ := strconv.ParseUint(maximum, 10, 64)
			pairs := [][2]string{
				{"0", "0"}, {maximum, "0"}, {"0", maximum}, {maximum, maximum},
				{maximum, strconv.FormatUint(upper-1, 10)}, {"21", "6"}, {"6", "21"},
				{"1", maximum}, {maximum, "1"},
			}
			if domain == "i" {
				pairs = append(pairs, [][2]string{
					{minimum, "0"}, {minimum, minimum}, {minimum, "-1"}, {minimum, "1"},
					{maximum, minimum}, {minimum, maximum}, {"-7", "2"}, {"7", "-2"},
				}...)
			}
			for _, pair := range pairs {
				rows = append(rows, integerOperationConstantRow{domain, typ, minimum, maximum, pair[0], pair[1]})
			}
		}
	}
	return rows
}

func TestCPPFrontendIntegerOperationConstants(t *testing.T) {
	operations := []struct {
		name, opcode    string
		binary, checked bool
	}{
		{"tryDiv", "integer-try-div", true, true},
		{"tryRem", "integer-try-rem", true, true},
		{"tryNeg", "integer-try-neg", false, true},
		{"tryAbs", "integer-try-abs", false, true},
		{"saturatingNeg", "integer-saturating-neg", false, false},
		{"saturatingAbs", "integer-saturating-abs", false, false},
		{"midpoint", "integer-midpoint", true, false},
		{"tryGcd", "integer-try-gcd", true, true},
		{"tryLcm", "integer-try-lcm", true, true},
	}

	var source, body, input strings.Builder
	source.WriteString("import * as console from \"std/console\";\n")
	for i, row := range integerOperationConstantRows() {
		fmt.Fprintln(&input, row.domain, row.min, row.max, row.left, row.right)
		operands := fmt.Sprintf("%s(%s)", row.typ, row.left)
		pair := operands + fmt.Sprintf(",%s(%s)", row.typ, row.right)
		var fields []string
		for j, operation := range operations {
			name := fmt.Sprintf("Value%d_%d", i, j)
			at, typ := operands, row.typ
			if operation.binary {
				at = pair
			}
			if operation.checked {
				typ = "{ok:boolean,value:" + row.typ + "}"
				fields = append(fields, name+".ok", name+".value")
			} else {
				fields = append(fields, name)
			}
			fmt.Fprintf(&source, "const %s:%s=%s(%s);\n", name, typ, operation.name, at)
		}
		fmt.Fprintf(&body, "console.log(%s);\n", strings.Join(fields, ","))
	}
	fmt.Fprintf(&source, "function main():void {\n%s}\n", body.String())

	module := standardTextModule(t, map[string]string{"main.kirsrc": source.String()}, "main.kirsrc", sourcecompiler.Options{})
	encoded, _, err := kir.Encode(module)
	if err != nil {
		t.Fatal(err)
	}
	for _, operation := range operations {
		if bytes.Contains(encoded, []byte(`"op":"`+operation.opcode+`"`)) {
			t.Fatalf("module constant left a runtime %s operation", operation.name)
		}
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, "testdata/integer_operation_constants_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(input.String()), &diagnostic)
	stderr := diagnostic.String()
	if len(output) == 0 || bytes.Count(output, []byte{'\n'}) != 104 || stderr != "" {
		t.Fatalf("incomplete reference transcript: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan", "valgrind-O0", "valgrind", "lsan"})
}
