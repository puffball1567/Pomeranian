package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

var classStaticGetterRejections = []string{
	`class A{static get n(v:int64):int64{return v;}}function result():int64{return 0;}`,
	`class A{static get n():void{}}function result():int64{return 0;}`,
	`class A{static get n():int64{return this.value;}}function result():int64{return 0;}`,
	`class A{static get n():int64{return 1;}static get n():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static get n():int64{return 1;}static n():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static n():int64{return 1;}static get n():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static get n():int64{return 1;}get n():int64{return 2;}}function result():int64{return 0;}`,
	`class A{n:int64;static get n():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static get n():int64{return 1;}n:int64;}function result():int64{return 0;}`,
	`class A{static get n():int64{return 1;}}function result():int64{return new A().n;}`,
	`class A{static get n():int64{return 1;}}function result():int64{return A.n();}`,
	`class A{static get n():int64{return 1;}}function result():int64{const f:()=>int64=A.n;return 0;}`,
	`class A{static get n():int64{return 1;}}function result():int64{A.n=2;return 0;}`,
	`class A{static get n():[2]int64{return [1,2];}}function result():int64{A.n[0]=2;return 0;}`,
	`class A{static get n():{v:int64}{return {v:1};}}function result():int64{A.n.v=2;return 0;}`,
	`class A{static get n():int64{return 1;}}function result():int64{const key="n";return A[key];}`,
	`class A{static get f():(v:int64)=>int64{return Plus;}}function Plus(v:int64):int64{return v;}function result():int64{return A.f();}`,
	`class A{static get f():(v:int64)=>int64{return Plus;}}function Plus(v:int64):int64{return v;}function result():int64{return A.f(true);}`,
	`class A{static get f():(v:int64)=>int64{return Plus;}}function Plus(v:int64=1):int64{return v;}function result():int64{return A.f();}`,
	`class A{static get f():(v:int64)=>int64{return Plus;}}function Plus(v:boolean):int64{return 1;}function result():int64{return 0;}`,
	`class A{static get n():uint8{return 256;}}function result():int64{return 0;}`,
	`class A{static get n():int64{return 1;}}const N:int64=A.n;function result():int64{return N;}`,
	`class A{static set n(v:int64=0):void{}}function result():int64{return 0;}`,
}

func TestCPPFrontendClassStaticGettersRejections(t *testing.T) {
	for i, source := range classStaticGetterRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, buildFrontend(t), source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid static getter must reject normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func classStaticGetterLimitSource(count int) string {
	var out strings.Builder
	out.WriteString("class A{static Method():int64{return 3;}")
	for i := 1; i < count; i++ {
		fmt.Fprintf(&out, "static get V%d():int64{return %d;}", i, i)
	}
	out.WriteString("}function result():int64{return A.Method()+A.V1;}")
	return out.String()
}

func TestCPPFrontendClassStaticGettersLoweringAndLimits(t *testing.T) {
	sources := []string{classStaticGettersSource, classStaticGetterLimitSource(64)}
	for _, test := range classStaticGetterSyntaxCases {
		sources = append(sources, test.source)
	}
	for _, source := range sources {
		data, diagnostic, err := invoke(t, buildFrontend(t), source)
		if err != nil || diagnostic != "" {
			t.Fatalf("frontend: %v %s", err, diagnostic)
		}
		for _, marker := range []string{"class:", "class-new", "class-static-reference", "class-static-getter", "member-call", "checked-value"} {
			if strings.Contains(string(data), marker) {
				t.Fatalf("source-only marker escaped into KIR: %s", marker)
			}
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	out, diagnostic, err := invoke(t, buildFrontend(t), classStaticGetterLimitSource(65))
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diagnostic, "static method declaration limit") {
		t.Fatalf("combined declaration limit must reject normally: %v %s", err, diagnostic)
	}
}

func TestCPPFrontendClassStaticGettersCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classStaticGettersSource}, {source: classStaticGetterLimitSource(64)}, {source: classStaticGetterLimitSource(65), reject: true}}
	for _, test := range classStaticGetterSyntaxCases {
		cases = append(cases, compilerMemoryCase{source: test.source})
	}
	for _, source := range classStaticGetterRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
