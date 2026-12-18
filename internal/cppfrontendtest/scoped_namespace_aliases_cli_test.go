package cppfrontendtest

import (
	"bytes"
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendScopedNamespaceAliasCLI(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/scoped-namespace-aliases/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
}
func TestCPPFrontendScopedNamespaceAliasFreestanding(t *testing.T) {
	source := `namespace API{namespace Alias=Math.Arithmetic;}namespace Math{namespace Arithmetic{type Word=int64;const Divisor:Word=31;const Bias:Word=7;function adjust(x:Word):Word{return x%Divisor+Bias;}function work(x:Word):Word{return adjust(x)*2;}}}function Evaluate(x:int64):int64{return API.Alias.work(x);}function result():int64{return Evaluate(14);}`
	raw, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "kir", Freestanding: true}, strings.NewReader(source))
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil || m.Memory != "" {
		t.Fatal("namespace introduced hosted storage", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluator")
	}
	checkFreestandingDifferential(t, cpp, symbol, func(x int64) int64 { return (x%31 + 7) * 2 })
}
