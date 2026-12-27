package cppfrontendtest

import (
	"fmt"
	"os/exec"
	"testing"
)

var classGetterRejections = []string{
	`class A{n:int64;get value(n:int64):int64{return n;}}function result():int64{return 0;}`,
	`class A{n:int64;get value():void{return;}}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{return 1;}get value():int64{return 2;}}function result():int64{return 0;}`,
	`class A{value:int64;get value():int64{return 1;}}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{return 1;}value():int64{return 2;}}function result():int64{return 0;}`,
	`class A{n:int64;value():int64{return 2;}get value():int64{return 1;}}function result():int64{return 0;}`,
	`class A{get value():int64{return 1;}value:int64;}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{this.n++;return this.n;}}function result():int64{return 0;}`,
	`class A{rows:[2]int64;get value():int64{this.rows[0]++;return 1;}}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{return "x";}}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{if(this.n>0){return 1;}}}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{return this.missing;}}function result():int64{return 0;}`,
	`class A{n:int64;get constructor():int64{return 1;}}function result():int64{return 0;}`,
	`class A{n:int64;set value(v:int64,other:int64):void{return;}}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{return this.n;}}function result():int64{let a=new A(1);a.value=2;return 0;}`,
	`class A{n:int64;get value():int64{return this.n;}}function result():int64{let a=new A(1);a.value++;return 0;}`,
	`class A{rows:[2]int64;get value():[2]int64{return this.rows;}}function result():int64{let a=new A([1,2]);a.value[0]=3;return 0;}`,
	`class A{n:int64;get value():int64{return this.n;}}function result():int64{const a=new A(1);return a.value();}`,
	`class A{n:int64;get value():int64{return this.n;}}function result():int64{const a=new A(1);const v:()=>int64=a.value;return v();}`,
	`function Plus(v:int64):int64{return v+1;}class A{n:int64;get action():(v:int64)=>int64{return Plus;}}function result():int64{return new A(1).action("x");}`,
	`class A{n:int64;get value():int64{return this.n;}}class B{n:int64;}function result():int64{return new B(1).value;}`,
	`class A{n:int64;other:int64;get value():int64{return this.n;}constructor(n:int64){this.n=n;this.other=this.value;}}function result():int64{return 0;}`,
	`class A{n:int64;get value():int64{return this.n;}}function result():int64{const a=new A(1);return a.missing;}`,
	`class A{n:int64;get value():int64{return this.n;}}function result():int64{return {n:1}.value;}`,
}

func TestCPPFrontendClassGettersRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range classGetterRejections {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, diagnostic, err := invoke(t, frontend, source)
			exit, ok := err.(*exec.ExitError)
			if !ok || exit.ExitCode() != 1 || len(out) != 0 || diagnostic == "" {
				t.Fatalf("invalid getter must reject normally without KIR: %v %s", err, diagnostic)
			}
		})
	}
}

func TestCPPFrontendClassGettersCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classGettersSource}, {source: classGettersSyntaxSource}}
	for _, source := range classGetterRejections {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
}
