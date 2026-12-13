package cppfrontendtest

import (
	"strings"
	"testing"
)

func TestCPPFrontendForDecisionDifferential(t *testing.T) {
	// GCC 11.4 reads the wrong value in the handwritten for update. The
	// generated C++ is still compared in both Clang and GCC modes.
	checkDecisionConditionMatrix(t, "for_decision", "clang++")
}

func TestCPPFrontendForDecisionRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for _, tc := range []struct{ body, want string }{
		{`for(;const x=1,xtra=2;) {break;}`, "expected ';'"},
		{`for(;const x;) {break;}`, "expected '='"},
		{`for(;let x="s";) {break;}`, "condition declaration requires"},
		{`for(;const x=true;x=false) {}`, "assignment to const"},
		{`for(let x=1;let x=2;) {break;}`, "duplicate local"},
		{`for(;const x=1;unused++){break;}`, "unknown value"},
		{`for(;const x=1;) {break;} let after=x;`, "unknown value"},
		{`for(;const x=1;temp++){let temp=2;}`, "unknown value"},
	} {
		out, diagnostic, err := invoke(t, frontend, `function result():int64{`+tc.body+`return 0;}`)
		if err == nil || len(out) != 0 || !strings.Contains(diagnostic, tc.want) {
			t.Errorf("%s: expected %q, got %v\n%s\n%s", tc.body, tc.want, err, diagnostic, out)
		}
	}
}
