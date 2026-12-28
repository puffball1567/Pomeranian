package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

const constructorDeferShapeHooks = `function Finish(v:int64=17):void{}function Text(v:string):void{}function Handled(v:int64):void{try{throw v;}catch(e){Finish(e);}}`

func constructorDeferShapes() []string {
	return []string{
		constructorDeferShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let v=41;defer Finish(v);v++;this.x=v;}else{defer Finish();this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorDeferShapeHooks + `class A{x:int64;y:int64;constructor(n:int64){if(n>0){this.x=20;defer Finish(this.x);this.y=22;}else{this.y=22;defer Finish(this.y);this.x=20;}}}function result():int64{const a=new A(1);return a.x+a.y;}`,
		constructorDeferShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){{let label="before";defer Text(label);label+="after";this.x=42;}}else{{defer Handled(n);this.x=42;}}}}function result():int64{return new A(0).x;}`,
		constructorDeferShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=38;let i=0;while(i<5){defer Finish(i);i++;if(i==2){continue;}if(i==4){break;}total+=i;}this.x=total;}else{defer Finish(n);this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorDeferShapeHooks + `class A{x:int64;y:int64;constructor(n:int64){switch(n){case 0:{defer Finish(0);this.x=20;}case 1:{defer Finish(1);this.x=21;this.y=21;}break;default:{defer Finish(2);this.x=20;this.y=22;}}}}function result():int64{const a=new A(0);return a.x+a.y;}`,
		constructorDeferShapeHooks + `class A{x:int64;constructor(n:int64){if(n<0){defer Finish(n);this.x=42;return;}else{defer Finish(0);this.x=41;}this.x++;}}function result():int64{return new A(-1).x+new A(0).x-42;}`,
		constructorDeferShapeHooks + `class A{base:int64=40;x:int64;constructor(n:int64){if(n>0){defer Finish(this.base);this.base+=2;this.x=this.base;}else{defer Finish(n);this.base+=2;this.x=this.base;}}}function result():int64{return new A(0).x;}`,
		constructorDeferShapeHooks + `class H{static set take(p:Box<int64>){const owned=p;}}class A{x:int64;constructor(n:int64){if(n>0){const p:Box<int64>=box(42);defer Finish(boxRead(p));this.x=boxRead(p);H.take=p;}else{defer Finish();this.x=42;}}}function result():int64{return new A(1).x;}`,
		`function Pair(v:{x:int64;text:string}):void{}class A{x:int64;constructor(n:int64){if(n>0){let v:{x:int64;text:string}={x:42,text:"original"};defer Pair(v);v.x=0;this.x=42;}else{defer Pair({x:0,text:"other"});this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class Point{x:int64=42;}function Value(v:Point):void{}function Call(f:(n:int64)=>int64):void{const answer=f(41);}function Next(n:int64):int64{return n+1;}class A{x:int64;constructor(n:int64){if(n>0){const value=new Point();defer Value(value);defer Call(Next);this.x=value.x;}else{defer Call(Next);this.x=42;}}}function result():int64{return new A(1).x;}`,
	}
}
func constructorDeferRejectedSources() []string {
	bodies := []string{
		`if(n>0){defer Finish(this.x);this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){this.x=n;defer Complete(this);this.y=n;}else{this.x=n;this.y=n;defer Finish();}`,
		`if(n>0){this.x=n;defer Finish(this.Read());this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){defer Finish(value);const value=n;this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){defer Finish();this.x=n;}else{defer Finish();this.y=n;}`,
		`while(n>0){defer Finish(n);this.x=n;this.y=n;n--;}`,
		`if(n>0){defer Finish("bad");this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){defer Missing();this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){defer Returns();this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){defer Takes(box(n));this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){const p=box(n);defer Borrows(boxRef(p));this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`if(n>0){defer Bad();this.x=n;this.y=n;}else{defer Finish();this.x=n;this.y=n;}`,
		`switch(n){case 0:defer Finish(n);this.x=n;this.y=n;break;default:this.x=n;this.y=n;}`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, constructorDeferShapeHooks+`function Complete(v:A):void{}function Returns():int64{return 1;}function Takes(v:Box<int64>):void{}function Borrows(v:Ref<int64>):void{}function Bad():void{throw 1;}class A{x:int64;y:int64;constructor(n:int64){`+body+`}Read():int64{return this.x+this.y;}}function result():int64{return 42;}`)
	}
	return append(sources, `function Finish(v:int64):void{}class A{readonly x:int64;constructor(n:int64){if(n>0){defer Finish(n);this.x=42;}else{defer Finish(n);this.x=42;}}}function result():int64{let a=new A(1);a.x=0;return a.x;}`)
}
func TestCPPFrontendConstructorDeferShapes(t *testing.T) {
	for i, source := range constructorDeferShapes() {
		t.Run(string(rune('A'+i)), func(t *testing.T) {
			m := classStaticSetterModule(t, source, false)
			cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
			if err != nil {
				t.Fatal(err)
			}
			checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
func TestCPPFrontendConstructorDeferRejections(t *testing.T) {
	for i, source := range constructorDeferRejectedSources() {
		out, diag, err := invoke(t, buildFrontend(t), source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatalf("case %d accepted/crashed: %v %s", i, err, diag)
		}
	}
}
func TestCPPFrontendConstructorDeferCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorDeferSource(false)}}
	for _, source := range constructorDeferShapes() {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range constructorDeferRejectedSources() {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d constructor-defer inputs preserve output/diagnostics under ASan/UBSan and Valgrind", len(cases))
}
func TestCPPFrontendConstructorDeferOwnershipRejection(t *testing.T) {
	source := constructorDeferShapeHooks + `class H{static set take(p:Box<int64>){const owned=p;}}class A{x:int64;constructor(n:int64){if(n>0){const p=box(n);H.take=p;defer Finish(boxRead(p));this.x=n;}else{defer Finish(n);this.x=n;}}}function result():int64{return new A(1).x;}`
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(source))
	if err == nil || len(out) != 0 || !strings.Contains(err.Error(), "after consume") {
		t.Fatal("constructor defer evaluated a consumed owner", err)
	}
}
