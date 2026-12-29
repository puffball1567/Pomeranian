package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

func complexValueRejections() []struct{ source, diagnostic string } {
	var cases []struct{ source, diagnostic string }
	for _, item := range []struct{ body, diagnostic string }{
		{`complex128(1);return 0;`, "expected ','"},
		{`complex64(1,2,3);return 0;`, "expected ')'"},
		{`let z=complex64(float64(1),2);return 0;`, "matching floating components"},
		{`let z=complex128(true,2);return 0;`, "matching floating components"},
		{`real(1);return 0;`, "real/imag requires one complex"},
		{`imag(complex128(1,2),complex128(3,4));return 0;`, "real/imag requires one complex"},
		{`let a=complex64(1,2)+complex128(3,4);return 0;`, "binary operand type mismatch"},
		{`let a=complex128(1,2)+1;return 0;`, "binary operand type mismatch"},
		{`let a=complex128(1,2)<complex128(3,4);return 0;`, "arithmetic or equality"},
		{`let a=complex128(1,2)%complex128(3,4);return 0;`, "arithmetic or equality"},
		{`let a=~complex128(1,2);return 0;`, "invalid unary operand"},
		{`let a=float64(complex128(1,2));return 0;`, "numeric conversion"},
		{`let a:Array<complex128> = [];return 0;`, "Array requires"},
		{`let a:Map<string,complex128>;return 0;`, "Map value"},
		{`let a=box(complex128(1,2));return 0;`, "Box"},
		{`let a:complex128=1;return 0;`, "initializer type mismatch"},
		{`switch(complex128(1,2)){default:return 0;}`, "complex switch"},
		{`let a=min(complex128(1,2),complex128(2,3));return 0;`, "min/max requires numeric arguments"},
	} {
		cases = append(cases, struct{ source, diagnostic string }{`function result():int64{` + item.body + `}`, item.diagnostic})
	}
	return cases
}

func TestCPPFrontendComplexValuesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, c := range complexValueRejections() {
		out, diag, err := invoke(t, frontend, c.source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diag, c.diagnostic) {
			t.Fatalf("case %d accepted, crashed or wrong diagnostic: %v %s; need %q", i, err, diag, c.diagnostic)
		}
	}
	for _, source := range []string{
		`export function expose(a:complex128):float64{return real(a);}`,
		`export function expose():complex64{return complex64(1,2);}`,
		`export c function expose(a:complex128):float64{return real(a);}`,
	} {
		out, diag, err := invokeLibrary(t, frontend, source)
		want := "public library"
		if strings.HasPrefix(source, "export c ") {
			want = "C ABI export parameter"
		}
		if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diag, want) {
			t.Fatal("undefined public complex ABI accepted", err, diag)
		}
	}
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(complexValueSource)); err == nil || len(out) != 0 {
		t.Fatal("undefined freestanding FP profile accepted")
	}
	data, diag, err := invoke(t, frontend, complexValueSource)
	if err != nil {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := kir.EmitGo(m, "sample"); err == nil {
		t.Fatal("retained Go output accepted complex KIR")
	}
}

func TestCPPFrontendComplexValuesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{complexValueSource, false}, {`function result():float64{return real(complex128(1.25,-.5));}`, false}}
	for _, c := range complexValueRejections() {
		cases = append(cases, compilerMemoryCase{c.source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected source cases; rejection paths exit normally without KIR", len(cases))
}
