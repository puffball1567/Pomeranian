package cppfrontendtest

import (
	"bytes"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func TestCPPFrontendModuleArrowsCLI(t *testing.T) {
	var out, diag bytes.Buffer
	err := sourcecli.Run("pomeranian", []string{"-frontend", buildFrontend(t), "-executable", "../../examples/module-generic-arrows.kirsrc"}, nil, &out, &diag)
	if err != nil {
		t.Fatal(err, diag.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "asan", "valgrind"})
}
func TestCPPFrontendModuleArrowsEquivalentIR(t *testing.T) {
	for _, pair := range [][2]string{
		{`function Id<T>(v:T):T{return v;}`, `const Id=<T>(v:T):T=>v;`},
		{`function Id<T extends integer>(v:T):T{return v+v;}`, `const Id=<T extends integer>(v:T):T=>v+v;`},
		{`function Id<T extends comparable=int64>(v:T,w:T=v):T{return w;}`, `const Id=<T extends comparable=int64>(v:T,w:T=v):T=>w;`},
		{`function Id<T extends comparable>(v:T):T{const saved=v;return ((x:T):T=>saved)(v);}`, `const Id=<T extends comparable>(v:T):T=>{const saved=v;return ((x:T):T=>saved)(v);};`},
	} {
		var encoded [2][]byte
		for i, s := range pair {
			b, err := generateCPPImport(t, s+`function result():int64{return Id(21);}`, sourcecompiler.Options{Emit: "kir"})
			if err != nil {
				t.Fatal(err)
			}
			encoded[i] = b
		}
		if !bytes.Equal(encoded[0], encoded[1]) {
			t.Fatal("module arrow changed the equivalent KIR", pair)
		}
	}
}
func TestCPPFrontendModuleArrowsLegacyDeclarations(t *testing.T) {
	testModuleGenericTransport(t)
	testModuleGenericRejections(t)
	testGenericArrowsRejections(t)
	// Ordinary const arrows keep their existing scalar, void and default forms.
	for _, s := range []string{`const Id=(v:int64):int64=>v;`, `const Id=(v:int64=42):int64=>{return v;};`, `function Void():void{}const V=():void=>Void();const Id=(v:int64):int64=>{V();return v;};`} {
		b, err := generateCPPImport(t, s+`function result():int64{return Id(42);}`, sourcecompiler.Options{Emit: "cpp"})
		if err != nil || !strings.Contains(string(b), "source_fn_") {
			t.Fatal("ordinary arrow regression", err)
		}
	}
}

func TestCPPFrontendModuleArrowsSelectionRegression(t *testing.T) {
	testDynamicSelectionDifferential(t)
	testDynamicSelectionEffects(t)
}
