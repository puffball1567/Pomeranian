package cppfrontendtest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

// Compile one program per mode. Each input produces one row with a column
// per named Pomeranian function, in the order used by the independent C++ client.
func checkIntegerMatrix(t *testing.T, source, path string, names []string, values []int64) {
	t.Helper()
	module := standardTextModule(t, map[string]string{"main.pome": source}, "main.pome", sourcecompiler.Options{})
	code, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, fn := range module.Functions {
		symbols[fn.Name] = fn.Symbol
	}
	var driver strings.Builder
	driver.WriteString("\n#include <iostream>\nint main() { std::int64_t x; while (std::cin >> x) {\n")
	for i, name := range names {
		if symbols[name] == "" {
			t.Fatalf("missing function %s", name)
		}
		separator := " "
		if i == len(names)-1 {
			separator = `\n`
		}
		fmt.Fprintf(&driver, "std::cout << %s(x) << '%s';\n", symbols[name], separator)
	}
	driver.WriteString("} }\n")
	code = append(code, driver.String()...)

	var input strings.Builder
	for _, value := range values {
		fmt.Fprintln(&input, value)
	}
	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, path, reference)
	want := string(runBinaryConsoleFixture(t, reference, strings.NewReader(input.String()), nil))
	rows := strings.Split(strings.TrimSuffix(want, "\n"), "\n")
	if len(rows) != len(values) {
		t.Fatalf("reference returned %d rows", len(rows))
	}
	for i, row := range rows {
		if len(strings.Fields(row)) != len(names) {
			t.Fatalf("incomplete reference row %d: %q", i, row)
		}
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, client := range []struct {
		name string
		code []byte
	}{{"reference", original}, {"generated", code}} {
		t.Run(client.name, func(t *testing.T) {
			checkMapNativeModes(t, client.code, input.String(), want, []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
		})
	}
}
