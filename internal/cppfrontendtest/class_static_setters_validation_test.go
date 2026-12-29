package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"os/exec"
	"strings"
	"testing"
)

func classStaticSetterShapes() []string {
	return []string{
		`type Alias=A;class A{public static set value(v:int64){if(v==42){return;}}}function result():int64{Alias["value"]=42;return 42;}`,
		`class A{static get value():int64{return 41;}static set value(v:int64){if(v!=42){throw 1;}}}function result():int64{try{A.value++;++A.value;}catch(error){return error;}return 42;}`,
		`class A{static set input(v:Box<int64>){boxWrite(v,boxRead(v)+1);}}function result():int64{let v:Box<int64>=box(41);A.input=v;return boxRead(v);}`,
		`class A{static set input(v:Box<int64>){const owner=v;}}function result():int64{const v:Box<int64>=box(41);A.input=v;return 42;}`,
		`class A{static set value(v:int64){const fn=(x:int64):int64=>{return x+1;};if(fn(v)!=42){throw 1;}}}function result():int64{const fn=():int64=>{try{A.value=41;}catch(error){return error;}return 42;};return fn();}`,
		`class A{static get value():uint8{return 255;}static set value(v:uint8){if(v!=uint8(0)){throw 1;}}}function result():int64{try{A.value++;}catch(error){return error;}return 42;}`,
		`class A{static get yes():boolean{return true;}static set yes(v:boolean){if(v){throw 1;}}static get no():boolean{return false;}static set no(v:boolean){if(!v){throw 1;}}}function result():int64{try{A.yes&&=false;A.no||=true;A.yes||=false;A.no&&=true;}catch(error){return error;}return 42;}`,
		`class setter_A{static value():int64{return 42;}}class A{static set value(v:int64){}}function result():int64{A.value=0;return setter_A.value();}`,
		`class A{static set value(v:int64){throw v;}}function result():int64{let n=0;try{A.value=42;}catch(e){n=e;}return n;}`,
		// The setter argument copy-initializes int64 from bool, as in C++.
		`class A{static set value(v:int64){if(v!=int64(1)){throw 1;}}}function result():int64{try{A.value=true;}catch(error){return error;}return 42;}`,
	}
}

func classStaticSetterRejectedSources() []string {
	return []string{
		`class A{static set value(){}}`,
		`class A{static set value(v:int64,w:int64){}}`,
		`class A{static set value(v:int64=1){}}`,
		`class A{static set value(...v:Array<int64>){}}`,
		`class A{static set value<T>(v:T){}}`,
		`class A{static set value(v:int64):int64{return v;}}`,
		`class A{static set value(v:int64){return v;}}`,
		`class A{static set value(v:int64){this.value=v;}}`,
		`class A{static set value(v:int64){}static set value(v:int64){}}`,
		`class A{static get value():boolean{return true;}static set value(v:int64){}}`,
		`class A{get value():int64{return 1;}static set value(v:int64){}}`,
		`class A{static set value(v:int64){}get value():int64{return 1;}}`,
		`class A{static readonly value:int64=1;static set value(v:int64){}}`,
		`class A{static set value(v:int64){}static value(v:int64):void{}}`,
		`class A{static set value(v:int64){}}function bad():int64{return A.value;}`,
		`class A{static set value(v:int64){}}function bad():void{A.value(42);}`,
		`class A{static set value(v:int64){}}function bad():void{const key="value";A[key]=42;}`,
		`class A{static set value(v:int64){}}function bad():void{A.value++;}`,
		`class A{static get value():int64{return 1;}}function bad():void{A.value=42;}`,
		`class A{static set value(v:int64){}}function bad(A:int64):void{A.value=42;}`,
		`class A{static set value(v:int64){}}function bad():void{A.value=42;const A=1;}`,
		`class A{static set value(v:int64){}}function bad():void{const A=1;const fn=():void=>{A.value=42;};fn();}`,
		`class A{static get value():[2]int64{return [1,2];}static set value(v:[2]int64){}}function bad():void{A.value[0]=42;}`,
		`class A{static get value():boolean{return true;}static set value(v:boolean){}}function bad():void{A.value+=true;}`,
		`class A{static get value():int64{return 1;}static set value(v:int64){}}function bad():void{A.value&&=true;}`,
	}
}

func classStaticSetterLimitSource(count int) string {
	var out strings.Builder
	out.WriteString("class A{")
	for i := 0; i < count; i++ {
		fmt.Fprintf(&out, "static set V%d(v:int64){}", i)
	}
	out.WriteString("}function result():int64{A.V0=42;return 42;}")
	return out.String()
}

func TestCPPFrontendClassStaticSetterShapes(t *testing.T) {
	for _, source := range classStaticSetterShapes() {
		m := classStaticSetterModule(t, source, false)
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
	classStaticSetterModule(t, classStaticSetterLimitSource(64), false)
}

func TestCPPFrontendClassStaticSetterRejections(t *testing.T) {
	sources := append(classStaticSetterRejectedSources(), classStaticSetterLimitSource(65))
	for _, source := range sources {
		if !strings.Contains(source, "function result") {
			source += `function result():int64{return 42;}`
		}
		out, diag, err := invoke(t, buildFrontend(t), source)
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() != 1 || len(out) != 0 || diag == "" {
			t.Fatal("invalid static setter accepted", err, diag, source)
		}
	}
}

func TestCPPFrontendClassStaticSetterCompilerMemory(t *testing.T) {
	cases := []compilerMemoryCase{{source: classStaticSetterPureSource}, {source: classStaticSetterLimitSource(64)}, {source: classStaticSetterLimitSource(65), reject: true}}
	for _, source := range classStaticSetterShapes() {
		cases = append(cases, compilerMemoryCase{source: source})
	}
	for _, source := range classStaticSetterRejectedSources() {
		cases = append(cases, compilerMemoryCase{source: source + `function result():int64{return 42;}`, reject: true})
	}
	checkFrontendCompilerMemoryCases(t, cases)
	t.Logf("%d accepted/rejected inputs preserve ordinary compiler output/diagnostics under ASan/UBSan and Valgrind", len(cases))
}
