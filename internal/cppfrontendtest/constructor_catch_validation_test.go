package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

const constructorCatchShapeHooks = `function Finish(v:int64):void{}function Raise(v:int64):void{throw v;}class H{static set take(p:Box<int64>){const owned=p;}}`

func constructorCatchShapes() []string {
	return []string{
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=0;try{throw 41;}catch(e){e++;total=e;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{base:int64=40;x:int64;constructor(n:int64){if(n>0){try{this.base++;Raise(n);}catch(e){this.base+=e;}this.x=this.base;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=0;try{try{throw 39;}catch(e){e+=2;throw e;}}catch(e){total=e+1;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=40;for(let i=0;i<4;i++){try{defer Finish(i);if(i==0){throw 1;}if(i==2){break;}total++;}catch(e){total+=e;continue;}}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=40;switch(n){case 1:try{throw 2;}catch(e){total+=e;break;}default:total++;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let text="before";try{defer Finish(len(text));text+="after";throw 31;}catch(e){text+="!";Finish(e);}this.x=30+len(text);}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=0;try{const p:Box<int64>=box(41);const value=boxRead(p);H.take=p;throw value;}catch(e){const p=box(e+1);total=boxRead(p);}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{base:int64=40;x:int64;constructor(n:int64){if(n>0){let total=0;try{Raise(this.base);}catch(e){total=this.base+e-38;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=40;try{{const total=2;Raise(total);}}catch(e){{const total=e;Finish(total);}total+=e;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=0;try{throw 41;}catch(e){const saved=e;const read=():int64=>saved+1;total=read();}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=0;try{total=40;throw 2;}catch(e){total+=e;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=40;try{defer Finish(total);total+=2;}catch(e){total=0;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){const p=box(9);const error=boxRef(p);if(n>0){let total=0;try{throw 41;}catch(error){error++;total=error;}this.x=total;}else{this.x=42;}assert(refRead(error).value==9);}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=0;try{throw 41;}catch(error){error++;total=error;}this.x=total;}else{this.x=42;}const error=box(9);Finish(boxRead(error));}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=0;try{throw 40;}catch(error){try{throw 1;}catch(error){error++;total=error;}total+=error;}this.x=total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
	}
}
func constructorCatchRejections() []string {
	bodies := []string{
		`if(n>0){try{Finish(this.x);}catch(e){}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw 1;}catch(e){Finish(this.x);}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){this.x=42;try{Inspect(this);}catch(e){}this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){throw n;this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw n;}catch(e){throw e;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw true;}catch(e){}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw 1;}catch(e:boolean){}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){let total=0;try{throw 1;}catch(e){total=e;}this.x=e;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){let total=0;try{const local=41;throw 1;}catch(e){total=local;}this.x=total;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw 1;}catch(e){const local=e;}this.x=local;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw 1;}catch(e){let e=42;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw 1;}catch(e){defer Bad();}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw 1;}catch(e){continue;}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){try{throw 1;}catch(e){}finally{}this.x=42;this.y=0;}else{this.x=42;this.y=0;}`,
		`if(n>0){let i=0;while(i<1){try{throw 1;}catch(e){this.x=42;}i++;}this.y=0;}else{this.x=42;this.y=0;}`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, constructorCatchShapeHooks+`function Inspect(v:A):void{}function Bad():void{throw 1;}class A{x:int64;y:int64;constructor(n:int64){`+body+`}}function result():int64{return 42;}`)
	}
	return append(sources,
		constructorCatchShapeHooks+`class A{x:int64;constructor(n:int64){const p=box(9);const error=boxRef(p);if(n>0){let total=0;try{total=refRead(error).value;throw 1;}catch(error){total+=error;}this.x=total;}else{this.x=42;}}}function result():int64{return 42;}`,
		constructorCatchShapeHooks+`class A{readonly x:int64;constructor(n:int64){if(n>0){let total=0;try{throw 41;}catch(e){total=e+1;}this.x=total;}else{this.x=42;}}}function result():int64{let a=new A(1);a.x=0;return a.x;}`)
}
func TestCPPFrontendConstructorCatchShapes(t *testing.T) {
	for _, source := range constructorCatchShapes() {
		m := classStaticSetterModule(t, source, false)
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
func TestCPPFrontendConstructorCatchRejections(t *testing.T) {
	for i, source := range constructorCatchRejections() {
		out, diag, err := invoke(t, buildFrontend(t), source)
		e, ok := err.(*exec.ExitError)
		if !ok || e.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted/crashed: %v %s", i, err, diag)
		}
	}
}
func TestCPPFrontendConstructorCatchCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorCatchSource(false)}}
	for _, s := range constructorCatchShapes() {
		cases = append(cases, compilerMemoryCase{source: s})
	}
	for _, s := range constructorCatchRejections() {
		cases = append(cases, compilerMemoryCase{source: s, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d constructor-catch inputs preserve output/diagnostics under ASan/UBSan and Valgrind", len(cases))
}
func TestCPPFrontendConstructorCatchOwnershipRejections(t *testing.T) {
	for _, s := range []string{
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){const p:Box<int64>=box(42);let total=0;try{H.take=p;throw 1;}catch(e){total=e;}this.x=boxRead(p)+total;}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorCatchShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let p:Box<int64>=box(42);try{p=box(0);throw 1;}catch(e){}this.x=boxRead(p);}else{this.x=42;}}}function result():int64{return new A(1).x;}`,
	} {
		out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(s))
		if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "outer owner") {
			t.Fatal("constructor admitted exceptional owner join", err)
		}
	}
}
