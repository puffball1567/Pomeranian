package cppfrontendtest

import (
	"context"
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
)

// Integral promotions, usual arithmetic conversions, compound assignment,
// literal typing and a constant-label switch against handwritten C++.
func TestCPPFrontendCPPIntegerRules(t *testing.T) {
	checkScalarParity(t, "cpp_integer_rules")
}

func TestCPPFrontendIntegerListNarrowing(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{
		`function result():int64{const a:uint8[1]=[uint8(255)+uint8(1)];return a[0];}`,
		`function result():int64{const a:uint8[1]=[int64(-2)+1];return a[0];}`,
		`function result():int64{let n:int32=7;const a:uint8[1]=[n];return a[0];}`,
	} {
		out, diagnostic, err := invoke(t, frontend, source)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "array element type mismatch") {
			t.Errorf("narrowing initializer was accepted or misdiagnosed: %s (%v %s)", source, err, diagnostic)
		}
	}
}

func TestCPPFrontendConstantFloatingIntegerRange(t *testing.T) {
	frontend := buildFrontend(t)
	for _, declaration := range []string{
		`const Value:int8=int8(128.0);`,
		`const Value:int64=9223372036854775808.0;`,
		`const Value:uint64=uint64(18446744073709551616.0);`,
		`const Value:uint8=uint8(-1.0);`,
		`const Value:int32=int32(0.0/0.0);`,
		`const Value:int32=int32(1.0/0.0);`,
	} {
		out, diagnostic, err := invoke(t, frontend, declaration+`function result():int64{return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "floating value is not representable") {
			t.Errorf("out-of-range constant conversion was accepted or misdiagnosed: %s (%v %s)", declaration, err, diagnostic)
		}
	}
	source := `const Value:int8=int8(-127.875);function result():int8{return Value;}`
	out, diagnostic, err := invoke(t, frontend, source)
	if err != nil {
		t.Fatalf("in-range conversion: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(out)
	if err != nil {
		t.Fatal(err)
	}
	value := module.Functions[0].Body[0].Value
	if value.Op != "constant" || value.Type != kir.TypeI8 || value.Value != "-127" {
		t.Fatalf("constant conversion did not fold into the result type: %+v", value)
	}
}

// [lex.icon]: an integer literal has the first type in its candidate list
// that can represent the value. The widths come from the selected data
// model; no data model selects the hosted LP64 target.
func TestCPPFrontendIntegerLiteralTypes(t *testing.T) {
	frontend := buildFrontend(t)
	type row struct {
		literal string
		want    map[string]kir.Type // keyed by data model
	}
	same := func(typ kir.Type) map[string]kir.Type {
		return map[string]kir.Type{"": typ, "lp64": typ, "llp64": typ, "ilp32": typ}
	}
	long := func(lp64, other kir.Type) map[string]kir.Type {
		return map[string]kir.Type{"": lp64, "lp64": lp64, "llp64": other, "ilp32": other}
	}
	rows := []row{
		{"7", same("i32")},
		{"2147483647", same("i32")},
		{"2147483648", same("i64")},
		{"9223372036854775807", same("i64")},
		{"0x7FFFFFFF", same("i32")},
		{"0xFFFFFFFF", same("u32")},
		{"0x100000000", same("i64")},
		{"0xFFFFFFFFFFFFFFFF", same("u64")},
		{"0b11", same("i32")},
		{"0o17", same("i32")},
		{"7u", same("u32")},
		{"7U", same("u32")},
		{"4294967296u", same("u64")},
		{"7l", long("i64", "i32")},
		{"7L", long("i64", "i32")},
		{"2147483648l", same("i64")},
		{"0xFFFFFFFFl", long("i64", "u32")},
		{"7ul", long("u64", "u32")},
		{"7LU", long("u64", "u32")},
		{"7ll", same("i64")},
		{"7LL", same("i64")},
		{"0xFFFFFFFFFFFFFFFFll", same("u64")},
		{"7ull", same("u64")},
		{"7uLL", same("u64")},
		{"1_000", same("i32")},
	}
	for _, model := range []string{"", "lp64", "llp64", "ilp32"} {
		for _, tc := range rows {
			source := "function probe(): void { const v = " + tc.literal + "; }\nfunction result(): int64_t { return 0; }"
			var args []string
			if model != "" {
				args = append(args, "--data-model", model)
			}
			data, diagnostic, err := invoke(t, frontend, source, args...)
			if err != nil {
				t.Fatalf("%s %q: %v %s", model, tc.literal, err, diagnostic)
			}
			module, err := kir.Decode(data)
			if err != nil {
				t.Fatal(err)
			}
			got := kir.Type("")
			for _, f := range module.Functions {
				if f.Name == "probe" && len(f.Body) > 0 {
					got = f.Body[0].Type
				}
			}
			if got != tc.want[model] {
				t.Errorf("data model %q, literal %s: type %s, want %s", model, tc.literal, got, tc.want[model])
			}
		}
	}
	for _, literal := range []string{"7lL", "7uu", "7lul", "7z", "0x1g"} {
		source := "function result(): int64_t { const v = " + literal + "; return 0; }"
		if _, diagnostic, err := invoke(t, frontend, source); err == nil {
			t.Errorf("accepted invalid literal %s", literal)
		} else if diagnostic == "" {
			t.Errorf("no diagnostic for %s", literal)
		}
	}
}

// Integer operations on constants whose evaluation is undefined in C++ are
// rejected; module constants and case labels are constant-evaluated, so
// those programs are ill-formed in C++ as well ([expr.const]/5.7).
func TestCPPFrontendIntegerUndefinedConstants(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ source, want string }{
		{`const X: int32_t = 2147483647 + 1; function result(): int64_t { return X; }`, "signed overflow"},
		{`const X: int64_t = 9223372036854775807 * 2; function result(): int64_t { return X; }`, "signed overflow"},
		{`function result(): int64_t { return 1 << 40; }`, "shift count 40"},
		{`function result(): int64_t { return 1 << -1; }`, "shift count is negative"},
		{`function result(): int64_t { const a: uint8_t = 1; return 1 << 32; }`, "shift count 32"},
		{`function result(): int64_t { return (-2147483647 - 1) / -1; }`, "not representable"},
		{`function result(): int64_t { return (-2147483647 - 1) % -1; }`, "not representable"},
		{`function result(): int64_t { return -(-2147483647 - 1); }`, "signed overflow"},
		{`function result(): int64_t { switch (1) { case 2147483647 + 1: return 1; } return 0; }`, "signed overflow"},
		{`function result(): int64_t { switch (1) { case 1 / 0: return 1; } return 0; }`, "division by zero"},
		{`function result(): int64_t { const a: uint8_t = 200; switch (a) { case 1: return 1; case 0 + 1: return 2; } return 0; }`, "duplicate switch constant"},
		{`function result(): int64_t { let a: uint8_t[1] = [1]; a[0] <<= 32; return 0; }`, "shift count 32"},
		{`function result(): int64_t { let x: int64_t = 3; return x << 64; }`, "shift count 64"},
		{`function result(): int64_t { let x: int32_t = 3; x <<= -1; return x; }`, "shift count is negative"},
	} {
		_, diagnostic, err := invoke(t, frontend, tc.source)
		if err == nil || !strings.Contains(diagnostic, tc.want) {
			t.Errorf("%s: want rejection containing %q, got %v %s", tc.source, tc.want, err, diagnostic)
		}
	}
	for _, source := range []string{
		`function result(): int64_t { return int64_t(1) << 40; }`,
		`function result(): int64_t { return -2147483648 / -1; }`,
		`function result(): int64_t { return 2147483647 + 1u; }`,
		`function result(): int64_t { return 1 << 31; }`,
		`function result(): int64_t { return false ? 1 / 0 : 2; }`,
		`function result(): int64_t { let a: uint8_t[1] = [250]; const d: int32_t = 10; a[0] += d; return int64_t(a[0]); }`,
	} {
		if _, diagnostic, err := invoke(t, frontend, source); err != nil {
			t.Errorf("%s: %v %s", source, err, diagnostic)
		}
	}
}

// A switch whose labels are all constants is a native C++ switch on the
// promoted subject. Runtime labels are a Pomeranian extension and use an
// ordered search instead.
func TestCPPFrontendNativeSwitchEmission(t *testing.T) {
	frontend := buildFrontend(t)
	generate := func(source string) string {
		t.Helper()
		data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{
			Frontend: frontend, Emit: "cpp", Executable: true,
		}, strings.NewReader(source))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	constant := generate(`function pick(n: uint8_t): int32_t {
  switch (n) { case 1: return 10; case 0x10: case 2 + 1: return 30; default: return 0; }
}
function result(): int64_t { return pick(3); }`)
	if !strings.Contains(constant, "switch (kir_switch_value") || strings.Contains(constant, "kir_switch_case") ||
		!strings.Contains(constant, "case 16LL: {") {
		t.Fatalf("constant labels did not use a native switch:\n%s", constant)
	}
	runtime := generate(`function pick(n: int32_t, m: int32_t): int32_t {
  switch (n) { case m: return 10; case 2: return 20; default: return 0; }
}
function result(): int64_t { return pick(3, 3); }`)
	if !strings.Contains(runtime, "kir_switch_case") || strings.Contains(runtime, "switch (kir_switch_value") {
		t.Fatalf("runtime labels did not use the ordered search:\n%s", runtime)
	}
}
