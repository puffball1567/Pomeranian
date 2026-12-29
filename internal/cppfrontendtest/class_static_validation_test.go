package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

const classStaticFormerRejection = `class A{static Read():int64{return 0;}}function result():int64{return 0;}`

const classStaticMappedOverloadSource = `class A{static Read(v:int64):int64{return v;}static Read(v:boolean):int64{return v?1:2;}}function result():int64{const input:int64[2]=[1,2];const values=map(input,A.Read);return values[0];}`

var classStaticRejections = []string{
	`class A{static Read(this:A):int64{return 1;}}function result():int64{return 0;}`,
	`class A{static Read():int64{return this.n;}}function result():int64{return 0;}`,
	`class A{static Read(v:int64):int64{return v;}}function result():int64{return A.Read("x");}`,
	`class A{static Read(v:int64):int64{return v;}}function result():int64{return A.Read();}`,
	`class A{static Read(v:int64):int64{return v;}}function result():int64{return A.Read(1,2);}`,
	`class A{static Read(v:int64):int64{return v;}static Read(v:int64):int64{return v+1;}}function result():int64{return 0;}`,
	`class A{static Read(v:int64=1):int64{return v;}static Read(v:boolean=true):int64{return v?1:2;}}function result():int64{return A.Read();}`,
	`class A{static Read(v:int64):int64{return v;}static Read(v:boolean):int64{return v?1:2;}}function result():int64{const f=A.Read;return 0;}`,
	`class A{static Read(v:int64):int64{return v;}static Read(v:boolean):int64{return v?1:2;}}function result():int64{const f:(v:string)=>int64=A.Read;return 0;}`,
	`class A{static Read(v:int64=1):int64{return v;}}function result():int64{let f:(v:int64)=>int64=A.Read;return f();}`,
	`class A{static Read():int64{return 1;}}function result():int64{return new A().Read();}`,
	`class A{Read():int64{return 1;}}function result():int64{return A.Read();}`,
	`class A{static Read():int64{return 1;}}class B{}function result():int64{return B.Read();}`,
	`class A{static Read():int64{return 1;}}function result():int64{return Read();}`,
	`class A{}function result():int64{return A.missing();}`,
	`class A{static n:int64=1;}function result():int64{return 0;}`,
	`class A{static constructor(){}}function result():int64{return 0;}`,
	`class A{static Read():int64{return 1;}Read():int64{return 2;}}function result():int64{return 0;}`,
	`class A{Read():int64{return 1;}static Read():int64{return 2;}}function result():int64{return 0;}`,
	`class A{Read:int64;static Read():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static Read():int64{return 1;}Read:int64;}function result():int64{return 0;}`,
	`class A{get Read():int64{return 1;}static Read():int64{return 2;}}function result():int64{return 0;}`,
	`class A{static Read():int64{return 1;}get Read():int64{return 2;}}function result():int64{return 0;}`,
	`class A{}type R={n:int64};function result():int64{return R.Read();}`,
	`class A{static Read():int64{return 1;}}function result():int64{const key="Read";return A[key]();}`,
	`class A{static Read():int64{return 1;}}function result():int64{return A["Read";}`,
	`class A{}function result():int64{const value=A;return 0;}`,
	`class A{static Read(v:int64=1):int64{return v;}}function result():int64{A.Read=2;return 0;}`,
	`class A{static Make():A{return new A();}}class B{}function result():int64{const b:B=A.Make();return 0;}`,
}

func TestCPPFrontendClassStaticRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range classStaticRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid static member must reject normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendClassStaticLowering(t *testing.T) {
	frontend := buildFrontend(t)
	for _, source := range []string{classStaticFormerRejection, classStaticSource, classStaticSyntaxSource} {
		data, diagnostic, err := invoke(t, frontend, source)
		if err != nil || diagnostic != "" {
			t.Fatalf("frontend: %v %s", err, diagnostic)
		}
		for _, marker := range []string{"class:", "class-new", "class-static", "member-call", "checked-value"} {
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
}

func classStaticLimitSource(count int) string {
	var out strings.Builder
	out.WriteString("class A{")
	for i := 0; i < count; i++ {
		fmt.Fprintf(&out, "static F%d():int64{return %d;}", i, i)
	}
	out.WriteString("}function result():int64{return A.F0();}")
	return out.String()
}

func TestCPPFrontendClassStaticLimits(t *testing.T) {
	for _, count := range []int{64, 65} {
		data, diagnostic, err := invoke(t, buildFrontend(t), classStaticLimitSource(count))
		if count == 64 {
			if err != nil || diagnostic != "" || len(data) == 0 {
				t.Fatalf("accepted limit: %v %s", err, diagnostic)
			}
		} else {
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(data) != 0 || !strings.Contains(diagnostic, "static method declaration limit") {
				t.Fatalf("rejected limit: %v %s", err, diagnostic)
			}
		}
	}
}

func TestCPPFrontendClassStaticCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classStaticSource}, {source: classStaticSyntaxSource}, {source: classStaticFormerRejection}, {source: classStaticLimitSource(64)}, {source: classStaticLimitSource(65), reject: true}}
	for _, source := range classStaticRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
