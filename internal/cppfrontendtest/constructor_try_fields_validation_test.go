package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

const constructorTryFieldShapeHooks = `function Finish(v:int64):void{}function Raise(v:int64):void{if(v>0){throw v;}}class H{static set take(p:Box<int64>){const owned=p;}}`

func constructorTryFieldShapes() []string {
	return []string{
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{Raise(n);this.x=42;}catch(e){this.x=e+41;}}}function result():int64{return new A(1).x+new A(0).x-42;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{throw n;}catch(e){this.x=e+41;}}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{base:int64=40;x:int64;constructor(n:int64){try{this.base++;throw n;}catch(e){this.x=this.base+e;}}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;y:int64;constructor(n:int64){try{if(n>0){throw n;}this.x=20;this.y=22;}catch(e){this.y=e+21;this.x=20;}}}function result():int64{const a=new A(0);const b=new A(1);return a.x+a.y+b.x+b.y-42;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;text:string;constructor(n:int64){try{this.x=0;this.text="pending";Raise(n);this.x=40;this.text="ok";}catch(e){this.text="ok";this.x=40;}}}function result():int64{const a=new A(1);return a.x+len(a.text);}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){try{Raise(n);this.x=42;}catch(e){this.x=42;}}else{try{this.x=42;}catch(e){this.x=42;}}}}function result():int64{return new A(1).x+new A(0).x-42;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;y:int64;constructor(n:int64){try{{this.x=20;this.y=22;}}catch(e){{this.y=22;this.x=20;}}}}function result():int64{const a=new A(1);return a.x+a.y;}`,
		constructorTryFieldShapeHooks + `class A{rows:[2]int64=[20,21];x:int64;constructor(n:int64){try{this.rows[1]++;Raise(n);this.x=this.rows[0]+this.rows[1];}catch(e){this.x=this.rows[0]+this.rows[1];}}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{const p:Box<int64>=box(42);this.x=boxRead(p);H.take=p;Raise(n);}catch(e){const p:Box<int64>=box(42);this.x=boxRead(p);}}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){const p=box(9);const error=boxRef(p);try{Raise(n);this.x=42;}catch(error){this.x=error+41;}assert(refRead(error).value==9);}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{Raise(n);this.x=42;}catch(error){this.x=error+41;}const error=box(9);Finish(boxRead(error));}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{throw 40;}catch(error){error++;const saved=error;const read=():int64=>saved+1;this.x=read();}}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{this.x=41;defer Finish(this.x);Raise(n);this.x++;}catch(e){defer Finish(e);this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{let total=40;for(let i=0;i<2;i++){switch(i){case 0:total++;continue;default:total++;}}this.x=total;}catch(e){this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorTryFieldShapeHooks + `class A{x:int64;y:int64;constructor(n:int64){if(n>0){try{this.x=42;}catch(e){this.x=42;}this.y=0;}else{this.x=42;this.y=0;}}}function result():int64{return new A(1).x;}`,
		`function See(v:A):void{const sum=v.x+v.y;}class A{x:int64;y:int64;constructor(n:int64){try{this.x=20;this.y=22;See(this);}catch(e){this.y=22;this.x=20;See(this);}}}function result():int64{const a=new A(1);return a.x+a.y;}`,
	}
}
func constructorTryFieldRejections() []string {
	bodies := []string{
		`try{this.x=n;}catch(e){this.y=e;}`,
		`try{this.x=n;this.y=n;}catch(e){this.x=e;}`,
		`try{this.x=n;Raise(n);this.y=n;}catch(e){this.y=this.x;this.x=e;}`,
		`try{Finish(this.x);this.x=n;this.y=n;}catch(e){this.x=e;this.y=e;}`,
		`try{this.x=n;Inspect(this);this.y=n;}catch(e){this.x=e;this.y=e;}`,
		`try{this.x=n;this.y=n;}catch(e){this.x="bad";this.y=e;}`,
		`try{this.x=n;this.y=n;}catch(e){throw e;}`,
		`try{this.x=n;this.y=n;return;}catch(e){this.x=e;this.y=e;}`,
		`try{continue;this.x=n;this.y=n;}catch(e){this.x=e;this.y=e;}`,
		`try{Finish(n);}catch(e){this.x=e;this.y=e;}`,
		`try{while(n>0){this.x=n;n--;}this.y=n;}catch(e){this.x=e;this.y=e;}`,
		`try{this.x+=n;this.y=n;}catch(e){this.x=e;this.y=e;}`,
		`try{this.x=n;this.y=n;}catch(e){const local=e;this.x=e;this.y=e;}Finish(local);`,
		`try{this.x=n;this.y=n;}catch(e){this.x=this.y;this.y=e;}`,
		`try{this.x=n;this.y=n;}catch(e){this.x=e;Inspect(this);this.y=e;}`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, constructorTryFieldShapeHooks+`function Inspect(v:A):void{}class A{x:int64;y:int64;constructor(n:int64){`+body+`}}function result():int64{return 42;}`)
	}
	sources = append(sources,
		constructorTryFieldShapeHooks+`class A{readonly x:int64;constructor(n:int64){try{Raise(n);this.x=42;}catch(e){this.x=42;}}}function result():int64{let a=new A(1);a.x=0;return a.x;}`,
		constructorTryFieldShapeHooks+`class A{x:int64;constructor(n:int64){try{`+strings.Repeat("Finish(0);", 4097)+`this.x=42;}catch(e){this.x=42;}}}function result():int64{return 42;}`)
	return sources
}
func TestCPPFrontendConstructorTryFieldsShapes(t *testing.T) {
	for _, source := range constructorTryFieldShapes() {
		m := classStaticSetterModule(t, source, false)
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
func TestCPPFrontendConstructorTryFieldsRejections(t *testing.T) {
	for i, source := range constructorTryFieldRejections() {
		out, diag, err := invoke(t, buildFrontend(t), source)
		e, ok := err.(*exec.ExitError)
		if !ok || e.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted/crashed: %v %s", i, err, diag)
		}
	}
}
func TestCPPFrontendConstructorTryFieldsCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorTryFieldSource(false)}}
	for _, s := range constructorTryFieldShapes() {
		cases = append(cases, compilerMemoryCase{source: s})
	}
	for _, s := range constructorTryFieldRejections() {
		cases = append(cases, compilerMemoryCase{source: s, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d try-initializer inputs preserve output/diagnostics under ASan/UBSan and Valgrind", len(cases))
}
func TestCPPFrontendConstructorTryFieldsOwnershipRejections(t *testing.T) {
	for _, effect := range []string{`H.take=p;`, `p=box(0);`} {
		source := constructorTryFieldShapeHooks + `class A{x:int64;constructor(n:int64){try{let p:Box<int64>=box(42);let code=0;try{` + effect + `throw n;}catch(inner){code=inner;}this.x=boxRead(p)+code;}catch(e){this.x=42;}}}function result():int64{return new A(1).x;}`
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(source))
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "outer owner") {
			t.Fatal("exceptional owner join admitted", err)
		}
	}
}
