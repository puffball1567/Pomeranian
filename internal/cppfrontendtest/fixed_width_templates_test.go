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

const fixedWidthTemplateProbes = `
template<class T> concept AcceptsInteger = requires(T a) { %s(a, a); };
template<class T> concept AcceptsSigned = requires(T a) { %s(a, a); };
template<class T> concept AcceptsUnsigned = requires(T a) { %s(a, a); };
template<class T> concept AcceptsNumber = requires(T a) { %s(a, a); };
template<class T> concept AcceptsOrdered = requires(T a) { %s(a, a); };
template<class T> concept AcceptsComparable = requires(T a) { %s(a, a); };

template<class T, bool Signed> constexpr bool integer_family =
  AcceptsInteger<T> && AcceptsNumber<T> && AcceptsOrdered<T> && AcceptsComparable<T> &&
  (AcceptsSigned<T> == Signed) && (AcceptsUnsigned<T> != Signed);
static_assert(integer_family<std::int8_t, true>);
static_assert(integer_family<std::int16_t, true>);
static_assert(integer_family<std::int32_t, true>);
static_assert(integer_family<std::int64_t, true>);
static_assert(integer_family<std::uint8_t, false>);
static_assert(integer_family<std::uint16_t, false>);
static_assert(integer_family<std::uint32_t, false>);
static_assert(integer_family<std::uint64_t, false>);

template<class T> constexpr bool excluded_integer =
  !AcceptsInteger<T> && !AcceptsSigned<T> && !AcceptsUnsigned<T>;
enum class Scoped : std::uint8_t {};
static_assert(excluded_integer<bool> && !AcceptsNumber<bool> && !AcceptsOrdered<bool> && AcceptsComparable<bool>);
static_assert(excluded_integer<char> && !AcceptsNumber<char> && !AcceptsOrdered<char> && !AcceptsComparable<char>);
static_assert(excluded_integer<char8_t>);
static_assert(excluded_integer<char16_t>);
static_assert(excluded_integer<char32_t>);
static_assert(excluded_integer<wchar_t>);
static_assert(excluded_integer<float> && AcceptsNumber<float> && AcceptsOrdered<float> && AcceptsComparable<float>);
static_assert(excluded_integer<Scoped> && !AcceptsNumber<Scoped> && !AcceptsOrdered<Scoped> && AcceptsComparable<Scoped>);
`

func TestCPPFrontendFixedWidthTemplates(t *testing.T) {
	const fixture = "testdata/fixed_width_templates"
	source, err := os.ReadFile(fixture + ".kirsrc")
	if err != nil {
		t.Fatal(err)
	}
	module := standardTextModule(t, map[string]string{"main.kirsrc": string(source)}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	symbols := make(map[string]string, len(module.Functions))
	for _, function := range module.Functions {
		symbols[function.Name] = function.Symbol
	}
	names := []string{"AddInteger", "AddSigned", "AddUnsigned", "AddNumber", "Less", "Equal"}
	probes := make([]any, 0, len(names))
	for _, name := range names {
		if symbols[name] == "" {
			t.Fatalf("missing generic function %s", name)
		}
		probes = append(probes, symbols[name])
	}
	cpp = fmt.Appendf(cpp, fixedWidthTemplateProbes, probes...)
	cpp = fmt.Appendf(cpp, "\nint main() { %s(); }\n", module.Entry)

	reference := filepath.Join(t.TempDir(), "reference")
	buildBinaryConsoleFixture(t, fixture+"_reference.cpp", reference)
	var diagnostic bytes.Buffer
	output := runBinaryConsoleFixture(t, reference, strings.NewReader(""), &diagnostic)
	const expected = "-128 -32768 -2147483648 -9223372036854775808\n1 1 1 1\ntrue true true\n"
	stderr := diagnostic.String()
	if string(output) != expected || stderr != "" {
		t.Fatalf("unexpected reference output: stdout %q, stderr %q", output, stderr)
	}
	checkNativeModes(t, cpp, "", string(output), &stderr, []string{"O2", "gcc", "asan-O0", "asan", "valgrind-O0", "valgrind", "lsan"})
}
