package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os/exec"
	"strings"
	"testing"
)

func deferredTypeRejections() []string {
	return []string{
		`function result():int64{defer 1;return 0;}`,
		`function result():int64{defer Missing();return 0;}`,
		`function F():int64{return 1;}function result():int64{defer F();return 0;}`,
		`function F():void{}function result():int64{defer;return 0;}`,
		"function F():void{}function result():int64{defer\nF();return 0;}",
		`function F():void{}function result():int64{defer {F();}return 0;}`,
		`function F(n:int64):void{}function result():int64{defer F();return 0;}`,
		`function F():void{}function result():int64{defer F(1);return 0;}`,
		`function F(n:(r:Ref<int64>)=>void):void{}function G(r:Ref<int64>):void{}function result():int64{defer F(G);return 0;}`,
		`function F(n:{owner:Box<int64>}):void{}function result():int64{defer F({owner:box(1)});return 0;}`,
		`function F(n:Box<int64>):void{}function result():int64{defer F(box(1));return 0;}`,
		`function F(n:Ref<int64>):void{}function result():int64{const p=box(1);defer F(boxRef(p));return 0;}`,
		`function F<T>(n:T):T{return n;}function result():int64{defer F<int64>(1);return 0;}`,
		`function F():void{}function Call(f:()=>void):void{defer f();}function result():int64{Call(F);return 0;}`,
		`function Bad():void{throw 1;}function result():int64{try{defer Bad();}catch(e){}return 0;}`,
		`function Bad():void{throw 1;}function Hidden():void{Bad();}function result():int64{try{defer Hidden();}catch(e){}return 0;}`,
		`function F():void{}function result():int64{return 0;defer F();}`,
		`function defer():void{}function result():int64{return 0;}`,
		`type defer=int64;function result():int64{return 0;}`,
		`function F():void{}function result():int64{switch(1){case 1:defer F();break;}return 0;}`,
	}
}

func TestCPPFrontendDeferredCallsRejections(t *testing.T) {
	frontend := buildFrontend(t)
	for i, source := range deferredTypeRejections() {
		out, diag, err := invoke(t, frontend, source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted/crashed: %v %s", i, err, diag)
		}
	}
	source := `function F(n:int64):void{}function result():int64{defer F(3);return 7;}`
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(source))
	if err != nil || !strings.Contains(string(data), "kir_defer_guard") || strings.Contains(string(data), "#include <memory>") {
		t.Fatalf("scalar defer must remain allocation-free: %v", err)
	}
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp", Freestanding: true}, strings.NewReader(source)); err == nil || len(out) != 0 {
		t.Fatal("defer bypassed the separately audited freestanding statement profile")
	}
	// Ownership checking is required for argument evaluation, even though no
	// reference is stored inside the guard.
	bad := `function F(n:int64):void{}function result():int64{const p=box(1);const moved=p;defer F(boxRead(p));return boxRead(moved);}`
	if out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, Emit: "cpp"}, strings.NewReader(bad)); err == nil || len(out) != 0 || !strings.Contains(err.Error(), "after consume") {
		t.Fatal("defer evaluated an already moved owner", err)
	}
}

func TestCPPFrontendDeferredCallsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{
		{`function F(n:int64):void{}function result():int64{defer F(3);return 7;}`, false},
		{`function F():void{try{throw 1;}catch(e){}}function result():int64{defer F();return 2;}`, false},
	}
	for _, source := range deferredTypeRejections() {
		cases = append(cases, compilerMemoryCase{source, true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected cleanup parser/type/effect cases", len(cases))
}
