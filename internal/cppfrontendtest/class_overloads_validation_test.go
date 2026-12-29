package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

var classOverloadRejections = []string{
	`class A{constructor(){}constructor(){}}`,
	`class A{x:int64;constructor(x:int64){this.x=x;}constructor(y:int64){this.x=y;}}`,
	`type N=int64;class A{x:int64;constructor(x:N){this.x=x;}constructor(y:int64){this.x=y;}}`,
	`class A{x:int64;constructor(x:int64=1){this.x=x;}constructor(y:int64=2){this.x=y;}}`,
	`class A{x:int64;constructor(x:int64=1){this.x=x;}constructor(s:string=""){this.x=len(s);}}function Use():A{return new A();}`,
	`class A{x:int64;constructor(x:int64){this.x=x;}constructor(s:string){this.x=len(s);}}function Use():A{return new A([true]);}`,
	`class A{x:int64;constructor(x:int64){this.x=x;}constructor(s:string){this.x=len(s);}}function Use():A{return new A(1,2);}`,
	`class A{x:int64;constructor(x:int64){this.x=x;}constructor(s:string){}}`,
	`class A{x:int64;F(x:int64):int64{return x;}F(y:int64):int64{return y;}}`,
	`type N=int64;class A{x:int64;F(x:N):int64{return x;}F(y:int64):int64{return y;}}`,
	`class A{x:int64;F(n:int64):int64{return n;}F(n:int64):string{return "";}}`,
	`class A{F:int64;F(x:string):int64{return len(x);}}`,
	`class A{F(x:string):int64{return len(x);}F:int64;}`,
	`class A{x:int64;F(n:int64=1):int64{return n;}F(s:string=""):int64{return len(s);}}function Use():int64{return new A(1).F();}`,
	`class A{x:int64;F(n:int64):int64{return n;}F(s:string):int64{return len(s);}}function Use():int64{return new A(1).F([true]);}`,
	`class A{x:int64;F(n:int64):int64{return n;}F(s:string):int64{return len(s);}}function Use():int64{const f=new A(1).F;return 0;}`,
	`class A{x:int64;F(n:int64):int64{return n;}F(s:string):int64{return len(s);}}function Use():int64{const f:(n:boolean)=>int64=new A(1).F;return 0;}`,
	`class A{x:int64;F(n:int64):int64{return n;}F(s:string):int64{return len(s);}}class B{x:int64;}function Use():int64{return new B(1).F(1);}`,
}

func classOverloadExpansionSource() string {
	var source strings.Builder
	source.WriteString("class A{values:[2048]int64=[")
	for i := 0; i < 2048; i++ {
		if i != 0 {
			source.WriteByte(',')
		}
		source.WriteByte('0')
	}
	source.WriteString("];")
	for i := 0; i < 64; i++ {
		source.WriteString("constructor(){}")
	}
	source.WriteString("}function result():int64{return 0;}")
	return source.String()
}

func TestCPPFrontendClassOverloadsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, declaration := range classOverloadRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, declaration+`function result():int64{return 0;}`)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid overload must exit normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
	var source strings.Builder
	source.WriteString("class A{")
	for i := 0; i < 65; i++ {
		source.WriteString("constructor(){}")
	}
	source.WriteString("}function result():int64{return 0;}")
	out, diagnostic, err := invoke(t, frontend, source.String())
	if err == nil || len(out) != 0 || !strings.Contains(diagnostic, "constructor overload limit exceeded") {
		t.Fatalf("overload count cap not enforced: %v %s", err, diagnostic)
	}
	out, diagnostic, err = invoke(t, frontend, classOverloadExpansionSource())
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || len(out) != 0 || !strings.Contains(diagnostic, "class expansion token limit exceeded") {
		t.Fatalf("expanded constructor token cap must reject normally: %v %s", err, diagnostic)
	}
}

func TestCPPFrontendClassOverloadsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classOverloadsSource}}
	for _, declaration := range classOverloadRejections {
		cases = append(cases, compilerMemoryCase{source: declaration + `function result():int64{return 0;}`, reject: true})
	}
	cases = append(cases, compilerMemoryCase{source: classOverloadExpansionSource(), reject: true})
	checkFrontendCompilerMemoryCases(t, cases)
}
