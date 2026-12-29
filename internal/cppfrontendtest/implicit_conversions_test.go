package cppfrontendtest

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
)

// Arguments, initializers, assignments, element writes and returns use C++
// copy-initialization conversions, compared with a handwritten C++ program.
func TestCPPFrontendImplicitConversions(t *testing.T) {
	checkScalarParity(t, "implicit_conversions")
}

// Integer literal operands keep type int under a floating destination; only
// the result converts, so `1 / 2` initializes a double with 0.
func TestCPPFrontendFloatingContextIntegerOperands(t *testing.T) {
	checkScalarParity(t, "floating_context_operands")
}

func TestCPPFrontendUnscopedEnumConversions(t *testing.T) {
	checkUnscopedEnums(t, "conversions.pome", "conversions.cpp", "1\n3\n-256\n56\n65535\n0\n-1\n255\n-1\n86\n0\n")
}

// C++ leaves an out-of-range floating-integral conversion undefined; the
// generated program traps instead of executing it.
func TestCPPFrontendFloatingIntegralConversionTraps(t *testing.T) {
	for _, source := range []string{
		`function Convert(x: double): int32_t { return x; } function result(): int64_t { return Convert(2147483648.0); }`,
		`function Convert(x: double): uint8_t { return x; } function result(): int64_t { return Convert(-1.0); }`,
		`function Convert(x: float): int64_t { return x; } function result(): int64_t { return Convert(float(0.0) / float(0.0)); }`,
		`function result(): int64_t { const big: double = 1e300; const n: int64_t = big; return n; }`,
	} {
		t.Run(source, func(t *testing.T) { checkCPPFrontendTrap(t, source) })
	}
}

func TestCPPFrontendImplicitConversionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ name, declarations, body, want string }{
		// [over.ics.rank]: integral and boolean conversions share one rank.
		{"integral or boolean", `function f(a:int32_t):int64_t{return 1;}
function f(a:bool):int64_t{return 2;}`, "return f(int64_t(3));", "ambiguous function overload"},
		{"two floating conversions", `function f(a:float):int64_t{return 1;}
function f(a:double):int64_t{return 2;}`, "return f(int32_t(3));", "ambiguous function overload"},
		{"signedness conversions", `function f(a:int32_t):int64_t{return 1;}
function f(a:uint32_t):int64_t{return 2;}`, "return f(int64_t(3));", "ambiguous function overload"},
		{"no arithmetic conversion to string", `function f(a:string):int64_t{return 1;}`, "return f(int32_t(1));", "call argument type mismatch"},
		{"no arithmetic conversion from string", "", `const n: int32_t = "1"; return n;`, "initializer type mismatch"},
		{"function pointer parameter", `function wide(n:int64_t):int64_t{return n;}`,
			"const fn: (n: int32_t) => int64_t = wide; return fn(int32_t(1));", "type mismatch"},
		// [dcl.init.list]/7: list-initialization rejects narrowing.
		{"narrowing array element", "", "let v: int64_t = 1; const xs: int32_t[1] = [v]; return xs[0];", "array element type mismatch"},
		{"floating array element", "", "const xs: [1]int32_t = [float(1.5)]; return xs[0];", "array element type mismatch"},
		{"integer to floating element", "", "const xs: Array<double> = [int32_t(1)]; return 0;", "dynamic array element type mismatch"},
		{"boolean array element", "", "const xs: [1]bool = [int8_t(1)]; return 0;", "array element type mismatch"},
		{"narrowing record field", "type P = { v: uint8_t };", "let v: int8_t = 1; const p: P = { v: v }; return p.v;", "record literal shape/type mismatch"},
		{"integer abs overload", "", "return int64_t(abs(int32_t(-1)));", "integer abs is not provided"},
		{"string math argument", "", `return int64_t(sin("1"));`, "floating math requires"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.declarations + "\nfunction result(): int64_t { " + tc.body + " }"
			if out, diagnostic, err := invoke(t, frontend, src); err == nil || len(out) != 0 || !strings.Contains(diagnostic, tc.want) {
				t.Fatalf("wanted %q, got %q (%v)", tc.want, diagnostic, err)
			}
		})
	}
}

func TestCPPFrontendUnscopedEnumConversionRejections(t *testing.T) {
	source := automaticEnumSource(t, filepath.Join("testdata", "unscoped_enums"))
	source.ModuleRoot = t.TempDir()
	source.SourceFile = filepath.Join(source.ModuleRoot, "invalid.pome")
	for _, tc := range []struct{ name, declarations, body, want string }{
		// int8_t-based State reaches int64_t and double only by conversions.
		{"two conversions", `function f(n: int64_t): int64_t { return 1; }
function f(n: double): int64_t { return 2; }`, "return f(State.Ready);", "ambiguous function overload"},
		// <cmath> adds overloads only for integer arguments; an enum would
		// need a conversion to each floating overload.
		{"cmath enum argument", "", "return int64_t(sin(State.Ready));", "floating math requires"},
		{"integer to enum", "function g(s: State): int64_t { return 1; }", "return g(int8_t(42));", "call argument type mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			program := `import cpp { State } from "device";
` + tc.declarations + `
function result(): int64_t { ` + tc.body + ` }`
			if err := os.WriteFile(source.SourceFile, []byte(program), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := sourcecompiler.Generate(context.Background(), source, nil)
			if err == nil || len(out) != 0 || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expected %q without output, got %v", tc.want, err)
			}
		})
	}
}
