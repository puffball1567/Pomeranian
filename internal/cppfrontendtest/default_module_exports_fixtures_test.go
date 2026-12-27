package cppfrontendtest

import "strings"

func defaultModuleExportFiles(kind string) map[string]string {
	files := starModuleExportFiles(false)
	files["config.kirsrc"] += `export default Visible;`
	files["types.kirsrc"] += `export type {ByteTable as default};`
	files["defaults/named.kirsrc"] = `import Bias,{Width} from "../config.kirsrc";const _source_default_0:int64=99;
export default function DefaultOffset(value:int64=Bias):int64{return value;}
export const Hygiene:int64=_source_default_0;export {Width as Size};`
	files["defaults/function.kirsrc"] = `import Bias from "../config.kirsrc";const _source_default_0:int64=99;
export default function(value:int64=Bias):int64{return value;}
export const Hygiene:int64=_source_default_0;`
	files["defaults/arrow.kirsrc"] = `import Bias from "../config.kirsrc";const _source_default_0:int64=99;
export default (value:int64=Bias):int64=>value;
export const Hygiene:int64=_source_default_0;`
	files["defaults/select.kirsrc"] = `export {default} from "./` + kind + `.kirsrc";`
	files["defaults/aliases.kirsrc"] = `export {default as Forwarded,default as default} from "./select.kirsrc";`
	files["defaults/type_api.kirsrc"] = `export type {default,Message,Action,Triple} from "../types.kirsrc";`
	files["defaults/component.kirsrc"] = `import type {Message} from "../types.kirsrc";const _source_default_0:int64=99;
export default (props:Message):Message=>{return {code:int16(props.code+1),text:props.text+"!"};};`
	files["api/index.kirsrc"] = strings.Replace(files["api/index.kirsrc"], "{Width,Text,Offset,Width as OtherWidth}", "{Width,Text,Width as OtherWidth}", 1) + `export {default as Offset} from "../defaults/aliases.kirsrc";`
	root := strings.Replace(files["main.kirsrc"], `import {ByteTable as FrozenBytes,Message as WireMessage,Action as Handler,Triple as ImportedTriple} from "./api/index.kirsrc";`, `import type FrozenBytes,{Message as WireMessage,Action as Handler,Triple as ImportedTriple} from "./defaults/type_api.kirsrc";`, 1)
	root = strings.Replace(root, "+Offset(seed)", "+Preferred(seed)+Another(seed)-seed+Hygiene-99", 1)
	files["main.kirsrc"] = `import Preferred,{Forwarded as Another} from "./defaults/aliases.kirsrc";
import {Hygiene} from "./defaults/` + kind + `.kirsrc";import Component from "./defaults/component.kirsrc";
` + root + `
function ComponentText(seed:uint64):string{const message:WireMessage={code:int16(seed),text:Text};return Component(message).text;}
function ComponentCode(seed:uint64):int64{const message:WireMessage={code:int16(seed),text:Text};return int64(Component(message).code);}`
	return files
}

func defaultModuleExportFreestandingFiles() map[string]string {
	return map[string]string{
		"types.kirsrc": `type Number=int64;export type {Number as default,Number};`,
		"value.kirsrc": `const Base:int64=17;export default Base;export const Width:int64=3;`,
		"apply.kirsrc": `import type Number from "./types.kirsrc";import Base,{Width} from "./value.kirsrc";export default function(value:Number=Base):Number{return value+Width;}`,
		"main.kirsrc":  `import type Number from "./types.kirsrc";import Apply from "./apply.kirsrc";function result():Number{return Apply()*2;}`,
	}
}
