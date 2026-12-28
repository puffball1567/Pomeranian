package cppfrontendtest

import (
	"os/exec"
	"testing"
)

func constructorAbandonedRejections() []string {
	bodies := []string{
		`if(n<=0){this.x=this.y;throw n;}else{this.x=40;}`,
		`if(n<=0){this.x=40;Inspect(this);throw n;}else{this.x=40;}`,
		`if(n<=0){this.x="wrong";throw n;}else{this.x=40;}`,
		`if(n<=0){this.missing=40;throw n;}else{this.x=40;}`,
		`if(n<=0){const scoped=40;this.x=scoped;throw n;}else{this.x=40;}Finish(scoped);`,
		`if(n<=0){this.x=40;throw n;}else{this.x=40;}`,
		`if(n<=0){this.x=40;throw true;}else{this.x=40;}`,
		`if(n<=0){this.x+=1;throw n;}else{this.x=40;}`,
		`if(n<=0){this.x=40;this.y=2;return;}else{this.x=40;}`,
		`if(n<=0){this.x=40;break;}else{this.x=40;}`,
		`if(n<=0){this.x=40;continue;}else{this.x=40;}`,
		`if(n<=0){this.x=40;throw n;}else{Finish(n);}`,
	}
	var sources []string
	for i, body := range bodies {
		handler := `this.x=42;this.y=0;`
		if i == 5 {
			handler = `this.x=this.x;this.y=0;`
		}
		sources = append(sources, constructorAbandonedHooks+`class A{base:int64=7;x:int64;y:int64;constructor(n:int64){try{`+body+`this.y=2;this.x+=this.y;}catch(e){`+handler+`}}}function result():int64{return 42;}`)
	}
	return sources
}

func TestCPPFrontendConstructorAbandonedRejections(t *testing.T) {
	for i, source := range constructorAbandonedRejections() {
		out, diag, err := invoke(t, buildFrontend(t), source)
		e, ok := err.(*exec.ExitError)
		if !ok || e.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted/crashed: %v %s", i, err, diag)
		}
	}
}

func TestCPPFrontendConstructorAbandonedCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorAbandonedSource(false, false)}, {source: constructorAbandonedSource(false, true)}}
	for _, s := range constructorAbandonedShapes() {
		cases = append(cases, compilerMemoryCase{source: s})
	}
	for _, s := range constructorAbandonedRejections() {
		cases = append(cases, compilerMemoryCase{source: s, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d abandoned-initialization inputs preserve output/diagnostics under completed memory modes", len(cases))
}
