package cppfrontendtest

import (
	"fmt"
	"path/filepath"
	"testing"
)

func argumentContextCompilerInputs(t *testing.T) []standardTextCompilerInput {
	valid := []map[string]string{argumentContextFiles()}
	for _, source := range []string{
		`function V<T>(seed:T,xs:Array<T>):Array<T>{return xs;}function result():int64{return arrayRead(V(int8(1),[42]),0).value==int8(42)?42:0;}`,
		`function V<T>(seed:T,xs:Array<T>):Array<T>{return xs;}function result():int64{return len(V(int8(1),[]));}`,
		`function Id<T>(v:T):T{return v;}function Apply<T extends comparable>(seed:T,callback:(v:T)=>T):T{return callback(seed);}function result():int64{return int64(Apply(int8(42),Id));}`,
		`function Id<T>(v:T):T{return v;}function F<T extends comparable>(seed:T,callback:(v:T)=>T):T{return (callback??Id<T>)(seed);}function result():int64{return F(42,null);}`,
		`function Prefix<T,TT>(seed:TT,xs:Array<TT>,tail:T):Array<TT>{return xs;}function result():int64{return int64(arrayRead(Prefix(int8(0),[42],true),0).value);}`,
		`function Choose<T=uint8>(value:T):T{return value;}function result():int64{return Choose(300)-258;}`,
		`function Pick<T>(seed:T,value:T):T{return value;}function result():int64{return Pick(float32(0.5),1.25)==float32(1.25)?42:0;}`,
		`function V<T extends comparable>(seed:T,xs:Array<T>):Array<T>{return xs;}function Forward<U extends comparable>(seed:U):Array<U>{return V(seed,[seed]);}function result():int64{return arrayRead(Forward(42),0).value;}`,
	} {
		valid = append(valid, map[string]string{"main.kirsrc": source})
	}
	var cases []standardTextCompilerInput
	for _, files := range valid {
		dir := writeSourceModules(t, files)
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), false})
	}
	for _, source := range []string{
		`function Pick<T>(seed:T,value:T):T{return value;}function F():int8{return Pick(int8(1),128);}`,
		`function Pick<T>(seed:T,value:T):T{return value;}function F():uint8{return Pick(uint8(1),256);}`,
		`function Pick<T>(seed:T,value:T):T{return value;}function F():int8{return Pick(int8(1),int64(2));}`,
		`function V<T>(seed:T,xs:Array<T>):Array<T>{return xs;}function F():int64{return len(V(int8(1),["wrong"]));}`,
		`function V<T>(seed:T,xs:Array<T>):Array<T>{return xs;}function F():int64{const xs:[1]int8=[int8(1)];return len(V(int8(1),xs));}`,
		`function V<T>(seed:T,xs:Array<T>):Array<T>{return xs;}function F():int64{const xs:Array<int64>=[1];return len(V(int8(1),xs));}`,
		`function Id<T>(v:T):T{return v;}function Apply<T extends comparable>(callback:(v:T)=>T,seed:T):T{return callback(seed);}function F():int64{return Apply(Id,42);}`,
		`function Id<T>(v:T):T{return v;}function Apply<T extends comparable>(seed:T,callback:(v:T)=>T):T{return callback(seed);}function F():int64{return Apply(42,Id<boolean>);}`,
		`function Id<T>(a:T,b:T):T{return a;}function Apply<T extends comparable>(seed:T,callback:(v:T)=>T):T{return callback(seed);}function F():int64{return Apply(42,Id);}`,
		`function Id<T>(v:T):boolean{return true;}function Apply<T extends comparable>(seed:T,callback:(v:T)=>T):T{return callback(seed);}function F():int64{return Apply(42,Id);}`,
		`function V<T>(xs:Array<T>,seed:T):Array<T>{return xs;}function F():int64{return len(V([],int8(1)));}`,
		`function Pick<T extends comparable>(seed:T,value:T):T{return value;}function F<U extends comparable>(seed:U):U{return Pick(seed,0);}`,
		`function Pick<T extends integer>(seed:T,value:T):T{return value;}function F<U extends integer>(seed:U):U{return Pick(seed,0);}`,
		`function V<T extends comparable>(seed:T,xs:Array<T>):Array<T>{return xs;}function F<U extends comparable>(seed:U):Array<U>{return V(seed,[0]);}`,
		`function Row<T>(seed:T,value:{v:T}):T{return value.v;}function F():int64{return Row(42,{other:42});}`,
		`function Row<T>(seed:T,value:{v:T}):T{return value.v;}function F():int64{return Row(42,{v:true});}`,
		`function F<T,U>(seed:T,callback:(v:U)=>U):T{return seed;}function Id<V>(v:V):V{return v;}function Run():int64{return F(42,Id);}`,
		`function V<T>(seed:T,xs:Array<T>):Array<T>{return xs;}function F():int64{return len(V<boolean>("wrong",[true]));}`,
	} {
		dir := writeSourceModules(t, map[string]string{"main.kirsrc": source + `function result():int64{return 0;}`})
		cases = append(cases, standardTextCompilerInput{filepath.Join(dir, "main.kirsrc"), true})
	}
	return cases
}
func testArgumentContextMemory(t *testing.T) {
	cases := argumentContextCompilerInputs(t)
	for i, c := range cases {
		t.Run(fmt.Sprintf("Module%d", i), func(t *testing.T) {
			checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{"", c.reject}}, false, "--source-file", c.path)
		})
	}
	t.Logf("%d compiler inputs: nine accepted and %d normally rejected", len(cases), len(cases)-9)
}
