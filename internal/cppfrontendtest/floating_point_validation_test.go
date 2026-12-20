package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

func floatingPointRejections() []string {
	var sources []string
	for _, body := range []string{
		`let x:float32=3.5e38;return 0;`, `let x:float64=1e309;return 0;`,
		`let x:float32=1e-46;return 0;`, `let x:float64=1e-999;return 0;`,
		`let x=1e+;return 0;`, `let x=1e;return 0;`, `let x=1._0;return 0;`,
		`let x=1_.0;return 0;`, `let x=1e_2;return 0;`, `let x=1.2__3;return 0;`,
		`let x=0x1.2p3;return 0;`, `let x=1.2f;return 0;`,
		`let x:float64=NaN;return 0;`, `let x:float64=Infinity;return 0;`,
		`let x:float64=1.0;return int64(x);`, `let x:float64=true;return 0;`,
		`let x:float32=float64(1.0);return 0;`, `let x:int64=1.5;return 0;`,
		`let x=1.0%2.0;return 0;`, `let x=1.0&2.0;return 0;`,
		`let x=1.0<<1;return 0;`, `let x=~1.0;return 0;`,
		`let x=1.0&&2.0;return 0;`, `let x=min(float32(1.0),float64(2.0));return 0;`,
		`let x:float64=1.0;switch(x){case 1.0:return 1;default:return 0;}`,
		`let x:float32=1.0;let y:float64=2.0;const z=x+y;return 0;`,
		`let x:[1]float32=[1.0];x[0]%=2.0;return 0;`,
		`let x:{v:float32}={v:float32(1.0)};x.v&=1.0;return 0;`,
		`const x=checkedAdd(1.0,2.0);return 0;`, `const x=bitCast<uint32>(1.0);return 0;`,
		`const x=toBytesLE(1.0);return 0;`, `let float32=1;return 0;`,
		`let x=1.0;return x;`,
		`let x=1.` + strings.Repeat("0", 256) + `;return 0;`,
	} {
		sources = append(sources, `function result():int64{`+body+`}`)
	}
	sources = append(sources, `const X:float64=1e309;function result():int64{return 0;}`,
		`function F(x:float32):float32{return x;}function result():int64{F(float64(1.0));return 0;}`)
	return sources
}

func TestCPPFrontendFloatingPointRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range floatingPointRejections() {
		out, diag, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted or crashed: %v %s", i, err, diag)
		}
	}
}

func TestCPPFrontendFloatingPointCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{floatingPointSource, false}, {`const X:float64=1.0;function result():int64{return 0;}`, false}, {`function result():float64{return -0.0;}`, false}, {`function result():float32{return 1.401298464324817e-45;}`, false}}
	for _, source := range floatingPointRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d valid/rejected sources x three memory modes; rejected inputs exit normally with no KIR", len(cases))
}

func TestCPPFrontendFloatingPointLiteralsAndProfiles(t *testing.T) {
	frontend := buildFrontend(t)
	for _, test := range []struct {
		source string
		typ    kir.Type
		value  string
	}{
		{`function result():float64{return -0.0;}`, kir.TypeF64, "-0.0"},
		{`function result():float32{return 1.401298464324817e-45;}`, kir.TypeF32, "1.401298464324817e-45"},
		{`function result():float64{return 4.9406564584124654e-324;}`, kir.TypeF64, "4.9406564584124654e-324"},
		{`function result():float64{return 1.7976931348623157e308;}`, kir.TypeF64, "1.7976931348623157e308"},
		{`function result():float32{return 3.4028234663852886e38;}`, kir.TypeF32, "3.4028234663852886e38"},
		{`function result():float64{return 0.0e999;}`, kir.TypeF64, "0.0e999"},
		{`function result():float64{return 1.e2;}`, kir.TypeF64, "1.e2"},
		{`function result():float64{return 2.E+1;}`, kir.TypeF64, "2.E+1"},
	} {
		data, diag, err := invoke(t, frontend, test.source)
		if err != nil || diag != "" {
			t.Fatalf("literal: %v %s", err, diag)
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		value := m.Functions[0].Body[0].Value
		if value.Type != test.typ || value.Value != test.value {
			t.Fatalf("literal lost type/spelling: %+v", value)
		}
		if _, err := kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
		if _, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(test.source)); err == nil {
			t.Fatal("freestanding profile must reject floats until target FP contracts exist")
		}
	}
}
