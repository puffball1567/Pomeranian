package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"testing"
)

func constructorTryGuardShapes() []string {
	bodies := []string{
		`if(n>0){this.x=40;this.y=2;}else{throw n;}this.x+=this.y;`,
		`if(n<=0){throw n;}else{this.y=2;this.x=40;}this.x+=this.y;`,
		`if(n>0){const scoped=box(40);defer Finish(boxRead(scoped));this.x=boxRead(scoped);this.y=2;}else{throw n;}this.x+=this.y;`,
		`if(n<=0){const scoped=box(n);defer Finish(boxRead(scoped));throw boxRead(scoped);}else{const scoped=40;this.x=scoped;this.y=2;}this.x+=this.y;`,
		`if(n<=0){throw n;}else{this.x=40;this.y=2;}if(n>10){throw n;}this.x+=this.y;`,
		`if(n>0){this.x=40;}else{throw n;}if(n>0){this.y=2;}else{throw n;}this.x+=this.y;`,
		`if(n>0){const read=():int64=>40;this.x=read();this.y=2;}else{throw n;}this.x+=this.y;`,
		`if(n<=0){throw n;}else{this.x=40;this.y=2;Finish(this.x);}this.x+=this.y;`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, constructorTryFieldShapeHooks+`class A{x:int64;y:int64;constructor(n:int64){try{`+body+`}catch(e){this.y=2;this.x=42;}}}function result():int64{return new A(1).x+new A(0).x+new A(11).x-84;}`)
	}
	return sources
}

func constructorTryGuardRejections() []string {
	bodies := []string{
		`if(n>0){this.x=42;}else{Finish(n);}`,
		`if(n>0){this.x=42;}else{throw n;}Finish(scoped);`,
		`if(n>0){const scoped=42;this.x=scoped;}else{throw n;}this.x=scoped;`,
		`if(n>0){Finish(this.x);this.x=42;}else{throw n;}`,
		`if(n>0){this.x="bad";}else{throw n;}`,
		`if(n>0){this.x=42;}else{this.x=41;throw n;}Finish(this.x);`,
	}
	var sources []string
	for i, body := range bodies {
		handler := `this.x=42;`
		if i == len(bodies)-1 {
			handler = `this.x=this.x;`
		}
		sources = append(sources, constructorTryFieldShapeHooks+`class A{x:int64;constructor(n:int64){try{`+body+`}catch(e){`+handler+`}}}function result():int64{return 42;}`)
	}
	return sources
}

func TestCPPFrontendConstructorTryGuardsShapes(t *testing.T) {
	for i, source := range constructorTryGuardShapes() {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			m := classStaticSetterModule(t, source, false)
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}

func TestCPPFrontendConstructorTryGuardsRejections(t *testing.T) {
	for i, source := range constructorTryGuardRejections() {
		out, diag, err := invoke(t, buildFrontend(t), source)
		e, ok := err.(*exec.ExitError)
		if !ok || e.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted/crashed: %v %s", i, err, diag)
		}
	}
}

func TestCPPFrontendConstructorTryGuardsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorTryGuardSource(false, false)}, {source: constructorTryGuardSource(false, true)}}
	for _, source := range constructorTryGuardShapes() {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range constructorTryGuardRejections() {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d guarded-initializer inputs preserve output/diagnostics under completed memory modes", len(cases))
}
