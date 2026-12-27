package cppfrontendtest

import (
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

func TestCPPFrontendOverloadPromotions(t *testing.T) {
	checkScalarParity(t, "overload_numeric")
}

func TestCPPFrontendOverloadLiteralConversion(t *testing.T) {
	const source = `function single(n: uint8_t): uint8_t { return n; }
function overloaded(n: uint8_t): uint8_t { return n; }
function overloaded(n: string): uint8_t { return 0; }
function result(): int64_t {
  const indirect: (n: uint8_t) => uint8_t = single;
  return single(300) + overloaded(300) + indirect(300);
}`
	data, diagnostic, err := invoke(t, buildFrontend(t), source)
	if err != nil {
		t.Fatalf("frontend: %v %s", err, diagnostic)
	}
	module, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(module, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	// Three calls each perform the C++ conversion of 300 to uint8_t (44).
	checkMapNativeModes(t, cpp, "", "132\n", []string{"O2", "asan"})
}

func TestCPPFrontendOverloadPromotionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ name, declarations, call, want string }{
		{"crossed ranks", `function f(a:int32_t,b:int64_t):int64_t{return 1;}
function f(a:int64_t,b:int32_t):int64_t{return 2;}`, "f(int16_t(1),int16_t(2))", "ambiguous function overload"},
		{"equal conversions", `function f(a:uint32_t):int64_t{return 1;}
function f(a:int64_t):int64_t{return 2;}`, "f(uint8_t(1))", "ambiguous function overload"},
		// f(1.25) with f(int32_t)/f(string) selects f(int32_t) as in C++;
		// testdata/implicit_conversions compares it with a C++ program.
		{"floating or integral", `function f(a:int32_t):int64_t{return 1;}
function f(a:float):int64_t{return 2;}`, "f(1.25)", "ambiguous function overload"},
		{"unrelated types", `function f(a:int32_t):int64_t{return 1;}
function f(a:int64_t):int64_t{return 2;}`, `f("1")`, "no matching function overload"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := tc.declarations + "\nfunction result(): int64_t { return " + tc.call + "; }"
			if out, diagnostic, err := invoke(t, frontend, src); err == nil || len(out) != 0 || !strings.Contains(diagnostic, tc.want) {
				t.Fatalf("wanted %q, got %q (%v)", tc.want, diagnostic, err)
			}
		})
	}
}
