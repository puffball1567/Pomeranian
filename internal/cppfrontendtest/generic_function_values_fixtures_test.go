package cppfrontendtest

import (
	"fmt"
	"strings"
)

const genericFunctionValueHelpers = `export function Copy<T>(value:T):T{return value;}
export function Pair<T>(value:T):[2]T{return [value,value];}
export function ArrayCopy<T>(values:Array<T>):Array<T>{return values;}
export function Empty<T>():Array<T>{return [];}
export function Same<T extends comparable>(a:T,b:T):boolean{return a==b;}
export function Add<T extends integer>(a:T,b:T):T{return a+b;}
export function Signed<T extends signedInteger>(a:T,b:T):T{return a-b;}
export function Unsigned<T extends unsignedInteger>(a:T,b:T):T{return a-b;}
export function Default<T>(a:T,b:T=a):T{return b;}
export function First<T,U>(a:T,tag:U):T{return a;}
export function Ignore<T>(value:T):void{}
export default Copy;export type Word=int64;`

var genericFunctionValueScalarFields = []string{"explicit", "inferred", "argument", "returned", "stored", "fallback", "defaulted"}
var genericFunctionValueArrayFields = []string{"original", "copy", "mapped", "empty"}

func genericFunctionValueFiles() map[string]string {
	var root strings.Builder
	root.WriteString(`import API from "./default.kirsrc";`)
	root.WriteString(strings.Replace(dynamicCollectionSource(), dynamicCollectionEffectsSource, "", 1))
	for i, f := range collectionFixtures() {
		fmt.Fprintf(&root, "function Apply%s(callback:(value:%s)=>%s,value:%s):%s{return callback(value);}\nfunction Get%s():(value:%s)=>%s{return API.Copy<%s>;}\n", f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		fmt.Fprintf(&root, "function Ref%s(seed:uint64,n:uint32):{", f.name)
		for _, field := range genericFunctionValueScalarFields {
			fmt.Fprintf(&root, "%s:%s,", field, f.name)
		}
		fmt.Fprintf(&root, "pair:[2]%s,", f.name)
		for _, field := range genericFunctionValueArrayFields {
			fmt.Fprintf(&root, "%s:Array<%s>,", field, f.name)
		}
		root.WriteString("equal:boolean")
		if i < 8 {
			fmt.Fprintf(&root, ",sum:%s,zero:%s", f.name, f.name)
		}
		fmt.Fprintf(&root, `}{const value:%s=%s;const xs=Make%s(seed,n);
const explicit=API.Copy<%s>;
const inferred:(value:%s)=>%s=API.Copy;
const pair=API.Pair<%s>;
const arrays:(values:Array<%s>)=>Array<%s>=API.ArrayCopy;
const empty:()=>Array<%s>=API.Empty;
const same:(a:%s,b:%s)=>boolean=API.Same;
const defaults:(a:%s,b:%s)=>%s=API.Default;
const functions:[2](value:%s)=>%s=[API.Copy<%s>,API.Copy];
const record:{f:(value:%s)=>%s}={f:API.Copy};
const optional:(value:%s)=>%s=null;const fallback=optional??API.Copy<%s>;
const discard:(value:%s)=>void=API.Ignore;discard?.(value);
return {explicit:explicit(value),inferred:inferred(value),argument:Apply%s(API.Copy,value),returned:Get%s()(value),stored:functions[0](record.f(value)),fallback:fallback(value),defaulted:defaults(value,value),pair:pair(value),original:xs,copy:arrays(xs),mapped:map(xs,API.Copy<%s>),empty:empty(),equal:same(value,value)`, f.name, f.items[0], f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name, f.name)
		if i < 8 {
			kind := "Unsigned"
			if i < 4 {
				kind = "Signed"
			}
			fmt.Fprintf(&root, ",sum:(API.Add<%s>)(value,value),zero:(API.%s<%s>)(value,value)", f.name, kind, f.name)
		}
		root.WriteString("};}\n")
	}
	root.WriteString(`type Packet={words:[2]string,code:int64};
function Score(n:int64):int64{const pair:[2]string=["a\0🐱","owned-012345678901234567890"];const original:Packet={words:pair,code:n%31};const copy:(value:Packet)=>Packet=API.Copy;let changed=copy(original);changed.words[0]="changed";const arrayCopy:(values:Array<string>)=>Array<string>=API.ArrayCopy;const words:Array<string>=[pair[0],pair[1]];let xs=arrayCopy(words);xs=arrayWrite(xs,0,"changed").value;return original.code+len(original.words[0])+len(original.words[1])+len(changed.words[0])+len(arrayRead(words,0).value)+len(arrayRead(xs,0).value);}
function result():int64{return Score(1);}`)
	return map[string]string{"values.kirsrc": genericFunctionValueHelpers, "api.kirsrc": `export * as Ops from "./values.kirsrc";`, "default.kirsrc": `import {Ops} from "./api.kirsrc";export default Ops;`, "main.kirsrc": root.String()}
}

func genericFunctionValueBadSources() []string {
	return []string{
		`const f=API.Copy;return 0;`,
		`const f:(v:int64)=>boolean=API.Copy;return 0;`,
		`const f:(v:int64)=>int64=API.Copy<boolean>;return 0;`,
		`const f=API.Copy<int64,boolean>;return 0;`,
		`const f=API.Add<boolean>;return 0;`,
		`const f=API.Signed<uint64>;return 0;`,
		`const f=API.Unsigned<int64>;return 0;`,
		`const f:(a:int64,b:boolean)=>int64=API.Copy;return 0;`,
		`const f:(a:int64,b:boolean)=>boolean=API.Same;return 0;`,
		`const f:(a:int64)=>int64=API.First;return 0;`,
		`const f=API.Default<int64>;return f();`,
		`const f=API.Copy<int64>;return f("invalid");`,
		`const f=API.Copy<int64>;const g=f<int64>;return 0;`,
		`const f=API.Copy<int64>;return f<int64>(1);`,
		`const f=API.Word<int64>;return 0;`,
	}
}
