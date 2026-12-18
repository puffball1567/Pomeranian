package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

var classPropertiesRejections = []string{
	`class A{constructor(private n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(protected n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(readonly public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n){}}function result():int64{return 0;}`,
	`class A{constructor(public {n}:{n:int64}){}}function result():int64{return 0;}`,
	`class A{constructor(readonly [n]:[1]int64){}}function result():int64{return 0;}`,
	`class A{constructor(public this:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n:void){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64,readonly n:int64){}}function result():int64{return 0;}`,
	`class A{n:int64;constructor(public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}n:int64;}function result():int64{return 0;}`,
	`class A{n():int64{return 1;}constructor(public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}n():int64{return 1;}}function result():int64{return 0;}`,
	`class A{static n():int64{return 1;}constructor(public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}static n():int64{return 1;}}function result():int64{return 0;}`,
	`class A{get n():int64{return 1;}constructor(public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}get n():int64{return 1;}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}constructor(gate:boolean,readonly n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(readonly n:int64){}constructor(gate:boolean,public n:int64){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}constructor(gate:boolean,public n:string){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64=1,readonly text:string){}}function result():int64{return 0;}`,
	`class A{constructor(public n:int64){}constructor(gate:boolean){}}function result():int64{return 0;}`,
	`class A{constructor(readonly n:int64){}}function result():int64{let a=new A(1);a.n=2;return a.n;}`,
	`class A{constructor(readonly rows:[2]string){}}function result():int64{let a=new A(["left","right"]);a.rows[0]+="copy";return 0;}`,
	`class A{constructor(readonly info:{n:int64}){}}function result():int64{let a=new A({n:1});a.info.n++;return 0;}`,
	`class A{public private n:int64;}function result():int64{return 0;}`,
	`class A{public static n:int64=1;}function result():int64{return 0;}`,
}

func TestCPPFrontendClassPropertiesRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range classPropertiesRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid property must reject normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendClassPropertiesCombinedModifiers(t *testing.T) {
	// Exercise the combined spelling with the same owning-value workload, rather
	// than adding a separate runtime path or relying only on modifier rejection.
	source := strings.Replace(classPropertiesSource, "readonly id:int64", "public readonly id:int64", 1)
	checkScalarLoopDifferential(t, source, classPropertiesOracle)
	invalid := `class A{constructor(public readonly n:int64){}}function result():int64{let a=new A(1);a.n++;return a.n;}`
	out, diagnostic, err := invoke(t, buildFrontend(t), invalid)
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diagnostic, "readonly") {
		t.Fatalf("combined readonly modifier must reject later writes: %v %s", err, diagnostic)
	}
}

func classPropertiesLimitSource(properties int) string {
	var out strings.Builder
	out.WriteString("class A{constructor(")
	for i := 0; i < properties; i++ {
		if i != 0 {
			out.WriteByte(',')
		}
		fmt.Fprintf(&out, "readonly n%d:int64=1", i)
	}
	out.WriteString("){}}function result():int64{return new A().n0;}")
	return out.String()
}

func TestCPPFrontendClassPropertiesLoweringAndLimits(t *testing.T) {
	frontend := buildFrontend(t)
	valid := []string{classPropertiesSource, classPropertiesLimitSource(64)}
	for _, tc := range classPropertiesSyntaxCases {
		valid = append(valid, tc.source)
	}
	for _, source := range valid {
		data, diagnostic, err := invoke(t, frontend, source)
		if err != nil || diagnostic != "" {
			t.Fatalf("frontend: %v %s", err, diagnostic)
		}
		for _, marker := range []string{"class:", "class-new", "class-constructor", "constructor-property", "member-call"} {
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
	data, diagnostic, err := invoke(t, frontend, classPropertiesLimitSource(65))
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || len(data) != 0 || !strings.Contains(diagnostic, "class field limit") {
		t.Fatalf("rejected limit: %v %s", err, diagnostic)
	}
}

func TestCPPFrontendClassPropertiesCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classPropertiesSource}, {source: classPropertiesLimitSource(64)}, {source: classPropertiesLimitSource(65), reject: true}}
	for _, tc := range classPropertiesSyntaxCases {
		cases = append(cases, compilerMemoryCase{source: tc.source})
	}
	for _, source := range classPropertiesRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
