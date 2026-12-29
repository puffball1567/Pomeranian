package cppfrontendtest

import (
	"context"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const constructorStaticShapeHooks = `class H{static get value():int64{return 31;}static set value(v:int64){}static set resource(v:Box<int64>){boxWrite(v,boxRead(v)+1);}static set take(v:Box<int64>){const owned=v;}}`

func constructorStaticShapes() []string {
	return []string{
		constructorStaticShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){H["value"]=n;this.x=42;}else{H.value=0;this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorStaticShapeHooks + `class A{x:int64;y:int64;constructor(n:int64){switch(n){case 0:H.value=0;this.x=20;case 1:H.value++;this.x=21;this.y=21;break;default:H.value=2;this.x=20;this.y=22;}}}function result():int64{const a=new A(0);return a.x+a.y;}`,
		constructorStaticShapeHooks + `class A{x:int64;constructor(n:int64){if(n<0){this.x=42;H.value=this.x;return;}else{H.value=0;this.x=41;}this.x++;}}function result():int64{return new A(-1).x+new A(0).x-42;}`,
		constructorStaticShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let total=38;let i=0;while(i<5){i++;if(i==2){continue;}if(i==4){break;}H.value+=i;total+=i;}this.x=total;}else{H.value=0;this.x=42;}}}function result():int64{return new A(1).x;}`,
		`class H{static set point(v:A){const sum=v.x+v.y;}}class A{x:int64;y:int64;constructor(n:int64){if(n>0){this.x=20;this.y=22;H.point=this;}else{this.y=22;this.x=20;H.point=this;}}}function result():int64{const a=new A(1);return a.x+a.y;}`,
		constructorStaticShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){let p:Box<int64>=box(41);H.resource=p;this.x=boxRead(p);}else{H.value=0;this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorStaticShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){const p:Box<int64>=box(42);this.x=boxRead(p);H.take=p;}else{H.take=box(0);this.x=42;}}}function result():int64{return new A(1).x;}`,
		constructorStaticShapeHooks + `class A{base:int64=40;x:int64;constructor(n:int64){if(n>0){H.value++;this.base+=2;this.x=this.base;}else{H.value=0;this.base+=2;this.x=this.base;}}}function result():int64{return new A(0).x;}`,
		constructorStaticShapeHooks + `class A{x:int64;y:int64;constructor(n:int64){if(n>0){{const local=20;H.value=local;this.x=local;this.y=22;}}else{{H.value=0;this.y=22;this.x=20;}}}}function result():int64{const a=new A(1);return a.x+a.y;}`,
		constructorStaticShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){const read=(x:int64):int64=>x+1;H.value=read(41);this.x=read(41);}else{H.value=0;this.x=42;}}}function result():int64{return new A(1).x;}`,
	}
}

func constructorStaticRejectedSources() []string {
	bodies := []string{
		`if(n>0){H.value=this.x;this.x=n;this.y=n;}else{H.value=0;this.x=n;this.y=n;}`,
		`if(n>0){this.x=n;H.value=this;this.y=n;}else{this.x=n;this.y=n;H.value=0;}`,
		`if(n>0){this.x=n;H.value=this.Read();this.y=n;}else{H.value=0;this.x=n;this.y=n;}`,
		`if(n>0){H.value=0;this.x+=n;this.y=n;}else{H.value=0;this.x=n;this.y=n;}`,
		`if(n>0){H.value=0;this.x=n;this.y=n;}else{H.value=0;}`,
		`if(n>0){H.value=0;this.x=n;}else{H.value=0;this.y=n;}`,
		`if(n>0){H.value=missing;this.x=n;this.y=n;}else{H.value=0;this.x=n;this.y=n;}`,
		`if(n>0){H.value=value;const value=n;this.x=n;this.y=n;}else{H.value=0;this.x=n;this.y=n;}`,
		`while(n>0){H.value=n;this.x=n;this.y=n;n--;}`,
		`if(n>0){H.value="bad";this.x=n;this.y=n;}else{H.value=0;this.x=n;this.y=n;}`,
	}
	var sources []string
	for _, body := range bodies {
		sources = append(sources, constructorStaticShapeHooks+`class A{x:int64;y:int64;constructor(n:int64){`+body+`}Read():int64{return this.x+this.y;}}function result():int64{return 42;}`)
	}
	return append(sources,
		`class H{static set value(v:int64){}}class A{x:int64;constructor(n:int64){if(n>0){H.value++;this.x=n;}else{H.value=0;this.x=n;}}}function result():int64{return 42;}`,
		constructorStaticShapeHooks+`class A{x:int64;constructor(H:int64){if(H>0){H.value=0;this.x=H;}else{this.x=0;H.value=0;}}}function result():int64{return 42;}`,
		constructorStaticShapeHooks+`class A{readonly x:int64;constructor(n:int64){if(n>0){H.value=0;this.x=42;}else{H.value=0;this.x=42;}}}function result():int64{let a=new A(1);a.x=0;return a.x;}`,
	)
}

func TestCPPFrontendConstructorStaticShapes(t *testing.T) {
	for _, source := range constructorStaticShapes() {
		m := classStaticSetterModule(t, source, false)
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
func TestCPPFrontendConstructorStaticRejections(t *testing.T) {
	for _, source := range constructorStaticRejectedSources() {
		out, diag, err := invoke(t, buildFrontend(t), source)
		if err == nil || len(out) != 0 || diag == "" {
			t.Fatal("invalid constructor static write accepted", source, err, diag)
		}
	}
}
func TestCPPFrontendConstructorStaticCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: constructorStaticSource(false)}}
	for _, source := range constructorStaticShapes() {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range constructorStaticRejectedSources() {
		cases = append(cases, compilerMemoryCase{source: source, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d constructor inputs preserve ordinary output/diagnostics under ASan/UBSan and Valgrind", len(cases))
}
func TestCPPFrontendConstructorStaticOwnershipRejection(t *testing.T) {
	source := constructorStaticShapeHooks + `class A{x:int64;constructor(n:int64){if(n>0){const p=box(n);H.take=p;this.x=boxRead(p);}else{H.value=0;this.x=0;}}}function result():int64{return new A(1).x;}`
	out, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: buildFrontend(t), Emit: "cpp"}, strings.NewReader(source))
	if err == nil || len(out) != 0 {
		t.Fatal("constructor owner reused after consuming static setter", err)
	}
}
