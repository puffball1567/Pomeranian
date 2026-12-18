package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

var classConstantRejections = []string{
	`class A{static readonly n:int64;}function result():int64{return 0;}`,
	`class A{static n:int64=1;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=Read();}function Read():int64{return 1;}function result():int64{return 0;}`,
	`class A{static get read():int64{return 1;}static readonly n:int64=A.read;}function result():int64{return 0;}`,
	`class A{static Read():int64{return 1;}static readonly n:int64=A.Read();}function result():int64{return 0;}`,
	`class A{static readonly n:int64=this.value;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=A.n+1;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=B.n;}class B{static readonly n:int64=A.n;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=ROOT;}const ROOT:int64=A.n;function result():int64{return 0;}`,
	`class A{static readonly n:int64=1;static readonly n:int64=2;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=1;static n():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static n():int64{return 1;}static readonly n:int64=2;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=1;static get n():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static get n():int64{return 1;}static readonly n:int64=2;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=1;n:int64;}function result():int64{return 0;}`,
	`class A{n:int64;static readonly n:int64=1;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=1;constructor(public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}static readonly n:int64=1;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=1;}function result():int64{return new A().n;}`,
	`class A{static readonly n:int64=1;}function result():int64{return A.n();}`,
	`class A{static readonly n:int64=1;}function result():int64{A.n=2;return 0;}`,
	`class A{static readonly n:[2]int64=[1,2];}function result():int64{A.n[0]++;return 0;}`,
	`class A{static readonly n:{v:int64}={v:1};}function result():int64{A.n.v=2;return 0;}`,
	`class A{static readonly n:int64=1;}function result():int64{const key="n";return A[key];}`,
	`class A{static readonly n:uint8=256;}function result():int64{return 0;}`,
	`class A{static readonly n:int64=true;}function result():int64{return 0;}`,
	`class A{static readonly n:()=>int64=Read;}function Read():int64{return 1;}function result():int64{return 0;}`,
	`class A{static readonly n:[2]int64=[1];}function result():int64{return 0;}`,
	`class A{static readonly count:int64=4097;static readonly rows:[A.count]int64=[];}function result():int64{return 0;}`,
	`class A{static readonly count:int64=len(A.rows);static readonly rows:[A.count]int64=[];}function result():int64{return 0;}`,
}

func TestCPPFrontendClassConstantsRejections(t *testing.T) {
	for i, source := range classConstantRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, buildFrontend(t), source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid class constant must reject normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func classConstantLimitSource(count int, fields bool) string {
	var source strings.Builder
	source.WriteString("class A{static Method():int64{return 3;}static get value():int64{return 4;}")
	for i := 2; i < count; i++ {
		fmt.Fprintf(&source, "static readonly C%d:int64=%d;", i, i)
	}
	if fields {
		for i := 0; i < 64; i++ {
			fmt.Fprintf(&source, "F%d:int64;", i)
		}
	}
	source.WriteString("}function result():int64{return A.Method()+A.value+A.C2;}")
	return source.String()
}

func TestCPPFrontendClassConstantsLoweringAndLimits(t *testing.T) {
	sources := []string{classConstantsSource, classConstantLimitSource(64, false), classConstantLimitSource(64, true)}
	for _, test := range classConstantSyntaxCases {
		sources = append(sources, test.source)
	}
	for _, source := range sources {
		data, diagnostic, err := invoke(t, buildFrontend(t), source)
		if err != nil || diagnostic != "" {
			t.Fatalf("frontend: %v %s", err, diagnostic)
		}
		for _, marker := range []string{"class:", "class-new", "class-static-reference", "class-static-getter", "global_constant", "checked-value"} {
			if strings.Contains(string(data), marker) {
				t.Fatalf("source-only marker escaped into KIR: %s", marker)
			}
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		for _, fn := range m.Functions {
			if strings.HasPrefix(fn.Name, "$class_static_") && fn.Name != "$class_static_A$Method" && fn.Name != "$class_static_A$value" && fn.Name != "$class_static_Config$Read" && fn.Name != "$class_static_Config$text" && fn.Name != "$class_static_A$Read" {
				t.Fatalf("constant introduced runtime function: %s", fn.Name)
			}
		}
		if _, err := kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	out, diagnostic, err := invoke(t, buildFrontend(t), classConstantLimitSource(65, false))
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diagnostic, "static method declaration limit") {
		t.Fatalf("combined declaration limit must reject normally: %v %s", err, diagnostic)
	}
}

func TestCPPFrontendClassConstantsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classConstantsSource}, {source: classConstantLimitSource(64, false)}, {source: classConstantLimitSource(64, true)}, {source: classConstantLimitSource(65, false), reject: true}}
	for _, test := range classConstantSyntaxCases {
		cases = append(cases, compilerMemoryCase{source: test.source})
	}
	for _, source := range classConstantRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}

func TestCPPFrontendClassConstantsDeclarationOrder(t *testing.T) {
	declarations := []string{`class A{static readonly width:uint8=SIZE;rows:[Alias.width]int64;}`, `type Alias=A;`, `const SIZE:uint8=uint8(len(SEED));`, `const SEED:[3]int64=[2,4,7];`, `const VALUE:uint8=Alias.width+uint8(SEED[1]);`}
	var visit func(int)
	count := 0
	visit = func(index int) {
		if index < len(declarations) {
			for i := index; i < len(declarations); i++ {
				declarations[index], declarations[i] = declarations[i], declarations[index]
				visit(index + 1)
				declarations[index], declarations[i] = declarations[i], declarations[index]
			}
			return
		}
		out, diagnostic, err := invoke(t, buildFrontend(t), strings.Join(declarations, "")+`function result():int64{return int64(VALUE);}`)
		if err != nil || diagnostic != "" {
			t.Fatalf("order %d: %v %s", count, err, diagnostic)
		}
		m, err := kir.Decode(out)
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, fn := range m.Functions {
			if fn.Name == "result" {
				value := fn.Body[0].Value
				if value == nil || value.Op != "convert" || len(value.Arguments) != 1 || value.Arguments[0].Value != "7" {
					t.Fatalf("order %d changed folded result: %+v", count, value)
				}
				found = true
			}
		}
		if !found {
			t.Fatal("result missing")
		}
		count++
	}
	visit(0)
	t.Logf("%d declaration permutations retain folded class constants and self-sized layouts", count)
}
