package cppfrontendtest

import (
	"fmt"
	"strings"
)

var moduleOverloadNames = []string{"Pick", "Walk", "Context", "Nullable", "Ignore", "Skip", "Echo", "Clone", "Choose", "Apply", "Default"}

func moduleOverloadFiles(direct bool) map[string]string {
	core := strings.Replace(functionOverloadDeclarations, "v:int64=3", "v:int64=PrivateDefault()", 1)
	core = strings.Replace(core, "v:int64=1/0", "v:int64=11", 1)
	for _, f := range collectionFixtures() {
		core += fmt.Sprintf("function Echo(value:%s):%s{return value;}\n", f.name, f.name)
	}
	core += `function Clone(value:[2]string):[2]string{return value;}
function Clone(value:{code:int64,text:string}):{code:int64,text:string}{return value;}`
	if direct {
		core = strings.ReplaceAll(core, "function ", "export function ")
	} else {
		core += "export {" + strings.Join(moduleOverloadNames, ",") + "};"
	}
	core = `import {Seed} from "./settings.kirsrc";function PrivateDefault():int64{return Seed;}` + core + `export type {Point,C,Text};export default Pick;`
	root := strings.ReplaceAll(functionOverloadEvaluate, "Context(", "API.Context(")
	root = strings.ReplaceAll(root, "Nullable(", "API.Nullable(")
	root = `import Pick,* as API from "./api/index.kirsrc";
import {Walk,Choose,Apply,Default,Ignore,Skip} from "./api/index.kirsrc";
import type {Point,C,Text} from "./api/index.kirsrc";
const Seed:int64=99;function PrivateDefault():int64{return Seed;}
export function Own(value:int64):int64{return value+1;}
export function Own(value:string):string{return value+"!";}
` + root
	for _, f := range collectionFixtures() {
		root += fmt.Sprintf("function Round%s(seed:uint64):{direct:%s,reference:%s}{const value:%s=%s;const callback:(value:%s)=>%s=API.Echo;return {direct:API.Echo(value),reference:callback(value)};}\n", f.name, f.name, f.name, f.name, f.items[0], f.name, f.name)
	}
	root += `function RootNumber(seed:uint64):int64{
 if(API.Pick(uint8_t(1)) != -1){return 0;}
 return Own(int64(seed));}
function RootText(seed:uint64):string{return Own(formatInteger(seed)+"\0🐱");}
function Shapes(seed:uint64):{original:[2]string,copy:[2]string,row:{code:int64,text:string},changed:{code:int64,text:string}}{
 const words:[2]string=[formatInteger(seed)+"\0🐱","owned-012345678901234567890"];
 let copy=API.Clone(words);copy[0]="changed";
 const row:{code:int64,text:string}={code:int64(seed),text:words[0]};
 let changed=API.Clone(row);changed.text="changed";
 return {original:words,copy:copy,row:row,changed:changed};}
function result():int64{return Evaluate(5);}`
	return map[string]string{
		"settings.kirsrc": `export const Seed:int64=3;`, "core.kirsrc": core,
		"api/left.kirsrc":  `export * from "../core.kirsrc";`,
		"api/right.kirsrc": `export * from ".././core.kirsrc";export {default as Forwarded} from "../core.kirsrc";`,
		"api/index.kirsrc": `export * from "./left.kirsrc";export * from "./right.kirsrc";export {default,Pick as Aliased} from "../core.kirsrc";`,
		"main.kirsrc":      root,
	}
}

func moduleOverloadBadFiles() []map[string]string {
	var cases []map[string]string
	for _, body := range []string{
		`return API.Pick(true,true,true);`,
		`return API.Pick(uint32_t(1));`,
		`const f=API.Pick;return 0;`,
		`const f:(value:uint8)=>int64=API.Pick;return 0;`,
		`const f:(value:int64)=>boolean=API.Pick;return 0;`,
		`const f:(value:int64)=>int64=API.Pick;return f(1,2);`,
		`return API.PrivateDefault();`,
		`return API.Echo();`,
		`return API.Echo([1,2]);`,
		`return API.Pick<int64>(1);`,
	} {
		cases = append(cases, map[string]string{"core.kirsrc": moduleOverloadFiles(false)["core.kirsrc"], "settings.kirsrc": `export const Seed:int64=3;`, "main.kirsrc": `import * as API from "./core.kirsrc";function result():int64{` + body + `}`})
	}
	for _, provider := range []string{
		`export function F(value:int64):int64{return value;}export function F(value:int64):int64{return value;}`,
		`type N=int64;function F(value:N):int64{return value;}function F(value:int64):int64{return value;}export {F};`,
		`function F(value:int64):int64{return value;}function F(value:int64):boolean{return true;}export default F;`,
		`function F(value:int64=1):int64{return value;}function F(value:int64=2):int64{return value;}export {F};`,
		`export function F<T>(value:T):T{return value;}export function F(value:boolean):boolean{return value;}`,
		`function F(...values:Array<int64>):int64{return len(values);}function F(...other:Array<int64>):int64{return len(other);}export {F};`,
		`const F=(value:int64):int64=>value;function F(value:boolean):int64{return 1;}export default F;`,
		`const F:int64=1;function F(value:boolean):int64{return 1;}export {F};`,
		`export c function F(value:int64):int64{return value;}function F(value:boolean):int64{return 1;}`,
	} {
		cases = append(cases, map[string]string{"core.kirsrc": provider, "main.kirsrc": `import * as API from "./core.kirsrc";function result():int64{return 0;}`})
	}
	for _, provider := range []string{
		`function F(value:int64=1):int64{return value;}function F(value:boolean=true):int64{return 1;}export default F;`,
		`function F(value:int64,other:int64=1):int64{return value;}function F(value:int64):int64{return value;}export default F;`,
	} {
		call := `API.default()`
		if strings.Contains(provider, "other:") {
			call = `API.default(1)`
		}
		cases = append(cases, map[string]string{"core.kirsrc": provider, "main.kirsrc": `import * as API from "./core.kirsrc";function result():int64{return ` + call + `;}`})
	}
	return cases
}
