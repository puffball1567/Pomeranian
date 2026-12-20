package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendOverloadPromotions(t *testing.T) {
	checkScalarParity(t, "overload_numeric")
}

func TestCPPFrontendOverloadPromotionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ name, declarations, call, want string }{
		{"crossed ranks", `function f(a:int32_t,b:int64_t):int64_t{return 1;}
function f(a:int64_t,b:int32_t):int64_t{return 2;}`, "f(int16_t(1),int16_t(2))", "ambiguous function overload"},
		{"equal conversions", `function f(a:uint32_t):int64_t{return 1;}
function f(a:int64_t):int64_t{return 2;}`, "f(uint8_t(1))", "ambiguous function overload"},
		{"float to integer", `function f(a:int32_t):int64_t{return 1;}
function f(a:string):int64_t{return 2;}`, "f(1.25)", "requires tryInteger"},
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
