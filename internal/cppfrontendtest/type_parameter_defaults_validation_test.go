package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func typeDefaultCompilerInputs(t *testing.T) []standardTextCompilerInput {
	t.Helper()
	valid := []map[string]string{typeParameterDefaultFiles()}
	for _, source := range []string{
		`function Empty<T=int64>():Array<T>{return [];}function result():int64{const f=Empty;return len(f())+len(Empty());}`,
		`function First<T=int64,U=T>(value:U):U{return value;}function result():int64{return int64(First<int8>(int8(42)));}`,
		`function Copy<T=boolean>(v:T):T{return v;}function result():int64{return Copy(42);}`,
		`function Empty<T=boolean>():Array<T>{return [];}function result():int64{const f:()=>Array<string>=Empty;return len(f());}`,
		`function Eq<T extends comparable=int64,U extends comparable=[2]T>(a:U,b:U):boolean{return a==b;}function result():int64{return Eq<int8>([1,2],[1,2])?42:0;}`,
		`function F<T=(v:int64)=>int64>():int64{return 42;}function result():int64{return F();}`,
		`function F<T=int64,U=Array<T>>(v:T):int64{return 42;}function G<V>(v:V):int64{return F<V>(v);}function result():int64{return G(1);}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var inputs []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, declaration := range []string{
		`function F<T=T>():int64{return 1;}`,
		`function F<T=U,U=int64>():int64{return 1;}`,
		`function F<T=int64,U>():int64{return 1;}`,
		`function F<T=void>():int64{return 1;}`,
		`function F<T extends integer=boolean>():int64{return 1;}`,
		`function F<T extends signedInteger=uint8>():int64{return 1;}`,
		`function F<T extends unsignedInteger=int8>():int64{return 1;}`,
		`function F<T extends comparable=Array<int64>>():int64{return 1;}`,
		`function F<T,U extends integer=T>():int64{return 1;}`,
		`function F<T=int64,U={value:T}>():int64{return 1;}`,
		`function F<T=int64,U=(value:T)=>T>():int64{return 1;}`,
		`function F<T=Box<int64>>():int64{return 1;}`,
		`function F<T=Ref<int64>>():int64{return 1;}`,
		`function F<T=Channel<int64>>():int64{return 1;}`,
		`function F<T=Task<int64>>():int64{return 1;}`,
		`function F<T=SharedBox<int64>>():int64{return 1;}`,
		`function F<T={owner:Box<int64>}>():int64{return 1;}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": declaration + `function result():int64{return 0;}`})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	for _, source := range []string{
		`function F<T=int64,U=boolean>(v:T,flag:U):T{return v;}function result():int64{return F<int64>(1,"bad");}`,
		`function F<T=int64>():int64{return 1;}function result():int64{return F<int64,boolean>();}`,
		`function F<T,U=boolean>(v:T):T{return v;}function result():int64{const f=F;return 0;}`,
		`function F<T extends integer=int8>(v:T):T{return v;}function result():int64{return F(true)?1:0;}`,
		`function F<T=uint8>(v:T):T{return v;}function result():int64{const f=F;return int64(f("bad"));}`,
		`function F<T=string>(v:Array<T>):Array<T>{return v;}function result():int64{return len(F([]));}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source})
		inputs = append(inputs, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return inputs
}

func testTypeParameterDefaultRejections(t *testing.T) {
	for i, c := range typeDefaultCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid type default accepted", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid type default rejected", i, err, diag)
		}
	}
}

func testTypeParameterDefaultMemory(t *testing.T) {
	inputs := typeDefaultCompilerInputs(t)
	for i, c := range inputs {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d type-default compiler inputs: 8 valid graphs and %d rejected declaration/call cases", len(inputs), len(inputs)-8)
}
