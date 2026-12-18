package cppfrontendtest

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

// These probes ask whether the generated template participates in overload
// resolution with each type, including types a validated KIR call cannot pass.
const comparableTemplateProbes = `
#include <unordered_map>
#include <vector>
template<class T> concept AcceptsEquality = requires(const T& a, const T& b) { %s(a, b); };
enum class Scoped : std::uint8_t {};
enum Unscoped : std::uint8_t {};
struct Other { bool operator==(const Other&) const = default; };
using Callback = std::int64_t (*)(std::int64_t) noexcept;
static_assert(AcceptsEquality<std::int64_t>);
static_assert(AcceptsEquality<std::string>);
static_assert(AcceptsEquality<Scoped>);
static_assert(AcceptsEquality<std::array<std::array<std::string, 2>, 3>>);
static_assert(!AcceptsEquality<Unscoped>);
static_assert(!AcceptsEquality<Callback>);
static_assert(!AcceptsEquality<std::array<Callback, 0>>);
static_assert(!AcceptsEquality<std::vector<std::int64_t>>);
static_assert(!AcceptsEquality<std::unordered_map<std::int64_t, std::int64_t>>);
static_assert(!AcceptsEquality<long double>);
static_assert(!AcceptsEquality<Other>);
`

func TestCPPFrontendComparableTemplates(t *testing.T) {
	const fixture = "testdata/comparable_templates"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, function := range module.Functions {
		if function.Name == "Equal" {
			symbol = function.Symbol
			break
		}
	}
	if symbol == "" {
		t.Fatal("generic Equal function missing from KIR")
	}
	cpp = fmt.Appendf(cpp, comparableTemplateProbes, symbol)
	cpp = fmt.Appendf(cpp, "\nint main() { %s(); }\n", module.Entry)

	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "true true false\ntrue false beta-01234567890123456789 gamma-01234567890123456789\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}
