package cppfrontendtest

import "strings"

var moduleGenericNames = []string{"GDValue", "GDCopy", "GDCollect", "GDEmpty", "GDFree", "GDCount", "GDFixed", "GDStep", "GDRelay", "GDMulti", "GDEqual", "GDSum", "GDSigned", "GDUnsigned", "Recur"}

func moduleGenericFiles(direct bool) map[string]string {
	core := strings.Replace(genericDefaultsHelpers, "function GDCount<T>(n:int64=1,", "function GDCount<T>(n:int64=PrivateCount(),", 1)
	core += `function Recur<T>(n:int64,value:T):T{if(n==0){return value;}return Recur(n-1,value);}`
	if direct {
		core = strings.ReplaceAll(core, "function ", "export function ")
	} else {
		core += "export {" + strings.Join(moduleGenericNames, ",") + "};"
	}
	core = `import {Base} from "./settings.kirsrc";const PrivateBias:int64=Base;function PrivateCount():int64{return PrivateBias;}` + core
	choice := `import {GDCopy} from "./core.kirsrc";export default GDCopy;`
	if direct {
		choice = `import * as Core from "./core.kirsrc";export default function Copy<U>(head:U,tail:U=head):Array<U>{return Core.GDCopy(head,tail);}`
	}
	root := strings.Replace(genericDefaultsSource(), genericDefaultsHelpers, "", 1)
	root = strings.Replace(root, dynamicCollectionEffectsSource, "", 1)
	for _, name := range moduleGenericNames {
		if name == "GDCopy" {
			continue
		}
		root = strings.ReplaceAll(root, name+"(", "API."+name+"(")
		root = strings.ReplaceAll(root, name+"<", "API."+name+"<")
	}
	root = `import * as API from "./api/index.kirsrc";import GDCopy from "./choice.kirsrc";import {GDValue as Pick} from "./core.kirsrc";
const Base:int64=99;function PrivateCount():int64{return Base;}
export function LocalIdentity<T>(value:T):T{return value;}
` + root + `
function Shape(seed:int64):int64{const pair:[2]string=["a\0🐱","owned-012345678901234567890"];const row:{words:[2]string,code:int64}={words:pair,code:seed};const rows=API.GDCollect(row);const copied=GDCopy(pair);return arrayRead(rows,1).value.code+len(arrayRead(copied,0).value[0])+len(arrayRead(copied,1).value[1]);}
function Score(n:int64):int64{const words:Array<string>=["a\0🐱","owned-012345678901234567890","third"];const part=slice(words,0,n);return len(API.GDRelay(part))*100+API.GDCount<string>()+Shape(n);}
function result():int64{return API.Recur(2,Pick(LocalIdentity<int64>(42)));}`
	return map[string]string{
		"settings.kirsrc":  `export const Base:int64=1;`,
		"core.kirsrc":      core,
		"choice.kirsrc":    choice,
		"relay.kirsrc":     `import * as Core from "./core.kirsrc";function Relay<U>(values:Array<U>,more:Array<U>=Core.GDEmpty<U>()):Array<U>{return Core.GDRelay<U>(values,more);}export {Relay as GDRelay};`,
		"api/left.kirsrc":  `export * from "../core.kirsrc";`,
		"api/right.kirsrc": `export * from ".././core.kirsrc";`,
		"api/index.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";export {GDRelay} from "../relay.kirsrc";export {default as GDCopy} from "../choice.kirsrc";`,
		"main.kirsrc":      root,
	}
}

func moduleGenericBadFiles() []map[string]string {
	var cases []map[string]string
	provider := `function Private<T>(value:T):T{return value;}export function Identity<T>(value:T):T{return Private(value);}export function Empty<T>(values:Array<T>=[]):Array<T>{return values;}export function Signed<T extends signedInteger>(value:T):T{return value;}export function Equal<T extends comparable>(a:T,b:T):boolean{return a==b;}export function Default<T>(a:T,b:T=a):T{return b;}export default Identity;`
	for _, source := range []string{
		`import {Private} from "./core.kirsrc";function result():int64{return Private(1);}`,
		`import type {Identity} from "./core.kirsrc";function result():int64{return 0;}`,
		`import * as API from "./core.kirsrc";function result():int64{return API.Private(1);}`,
		`import {Identity} from "./core.kirsrc";function result():int64{return Identity<int64,boolean>(1);}`,
		`import {Identity} from "./core.kirsrc";function result():int64{return Identity<boolean>("invalid");}`,
		`import {Empty} from "./core.kirsrc";function result():int64{return len(Empty());}`,
		`import {Default} from "./core.kirsrc";function result():int64{return Default(1,"invalid");}`,
		`import {Default} from "./core.kirsrc";function result():uint8{return Default<uint8>(1,"invalid");}`,
		`import * as API from "./core.kirsrc";function result():int64{return int64(API.Signed<uint32>(1));}`,
		`import * as API from "./core.kirsrc";function result():boolean{return API.Equal([1,2],["x","y"]);}`,
		`import {Identity} from "./core.kirsrc";function result():int64{const f:(x:int64)=>boolean=Identity;return f(1)?1:0;}`,
		`import Identity from "./core.kirsrc";function result():int64{return Identity<int64,boolean>(1);}`,
		`import * as API from "./core.kirsrc";function result():int64{return API.default();}`,
		`import * as API from "./core.kirsrc";type Invalid=[API.Identity(2)]int64;function result():int64{return 0;}`,
		`export c function Identity<T>(value:T):T{return value;}function result():int64{return 0;}`,
		`export function result<T>():int64{return 0;}`,
		`export function Identity<T>(value:T):T{return value;}export function Identity(value:int64):int64{return value;}function result():int64{return 0;}`,
		`export const Identity=<T>(value:T):T=>value+value;function result():int64{return 0;}`,
	} {
		cases = append(cases, map[string]string{"core.kirsrc": provider, "main.kirsrc": source})
	}
	cases = append(cases,
		map[string]string{"core.kirsrc": `export function Invalid<T>(value:T=1):T{return value;}`, "main.kirsrc": `import {Invalid} from "./core.kirsrc";function result():int64{return 0;}`},
		map[string]string{"core.kirsrc": `export function Invalid<T>(value:T):T{return Unknown(value);}`, "main.kirsrc": `import {Invalid} from "./core.kirsrc";function result():int64{return 0;}`},
		map[string]string{"core.kirsrc": `export function Invalid<U extends integer>(value:U):U{return Signed(value);}function Signed<T extends signedInteger>(value:T):T{return value;}`, "main.kirsrc": `import {Invalid} from "./core.kirsrc";function result():int64{return 0;}`},
	)
	return cases
}
