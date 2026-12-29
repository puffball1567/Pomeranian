package cppfrontendtest

import (
	"fmt"
	"strings"
)

func enumMapKeyFiles() map[string]string {
	var types, core, main strings.Builder
	core.WriteString(`import type * as Types from "./types.kirsrc";`)
	main.WriteString(`import * as Core from "./core.kirsrc";function Evaluate(x:uint64,y:uint64):[456]uint64{return [`)
	for _, p := range enumProfiles {
		fmt.Fprintf(&types, `export type E%s=CppEnum<"native_enums.hpp","enum_fixture::%s",%s>;export type Table%s=Map<E%s,uint64>;export type Packet%s={key:E%s,values:Array<string>,run:(v:E%s)=>E%s};`, p.name, p.name, p.source, p.name, p.name, p.name, p.name, p.name, p.name)
		core.WriteString(strings.NewReplacer("$N", p.name, "$T", p.source).Replace(`
function Copy$N<V extends comparable>(v:Map<Types.E$N,V>):Map<Types.E$N,V>{return v;}
function Identity$N(v:Types.E$N):Types.E$N{return v;}
export function Run$N(x:uint64,y:uint64):[56]uint64{
 const a=enumFromValue<Types.E$N>($T(x));const b=enumFromValue<Types.E$N>($T(y));
 let absent=enumFromValue<Types.E$N>($T(uint64(enumValue(a))+1));
 if(absent==b){absent=enumFromValue<Types.E$N>($T(uint64(enumValue(absent))+1));}
 let table:Types.Table$N=new Map<Types.E$N,uint64>();table=mapSet(table,a,x);const first=table;table=mapSet(table,b,y);const saved=table;
 const gotA=mapGet(table,a);const gotB=mapGet(table,b);const missing=mapGet(table,absent);const replaced=mapSet(table,a,uint64(77));const deleted=mapDelete(replaced,b);
 const keys=toSorted(mapKeys(table));const values=mapValues(table);let sum:uint64=0;for(const v of values){sum+=v;}
 const entries=mapEntries(table);const round=mapFromEntries(entries);const constructed=new Map<Types.E$N,uint64>(entries);
 const bulkKeys:Array<Types.E$N>=[a,b,a];const bulkValues:Array<uint64>=[11,22,33];const bulk=mapFromArrays(bulkKeys,bulkValues);const mismatch=mapFromArrays(bulkKeys,slice(bulkValues,0,1));const merged=mapMerge(table,bulk.value);
 let iteration=table;let visited:uint64=0;let total:uint64=0;for(const entry of iteration){visited++;if(visited>uint64(2)){break;}total+=entry.value;iteration=mapDelete(iteration,entry.key);}
 const enumValues=mapSet(new Map<Types.E$N,Types.E$N>(),a,b);const missingEnum=mapGet(enumValues,absent);
 const text="\0owned-012345678901234567890";const words=mapSet(new Map<Types.E$N,string>(),a,text);const changed=mapSet(words,a,text+"tail");const noWord=mapGet(words,absent);
 const packet:Types.Packet$N={key:b,values:[text],run:Identity$N};const packets=mapSet(new Map<Types.E$N,Types.Packet$N>(),a,packet);let local=mapGet(packets,a).value;local.values=arrayWrite(local.values,0,"changed").value;local.key=absent;local.run=null;const original=mapGet(packets,a).value;const noPacket=mapGet(packets,absent).value;
 const callbacks=mapSet(new Map<Types.E$N,(v:Types.E$N)=>Types.E$N>(),a,Identity$N);const called=(mapGet(callbacks,a).value??Identity$N)(b);
 const inner=mapSet(new Map<Types.E$N,boolean>(),b,true);const outer=mapSet(new Map<Types.E$N,Map<Types.E$N,boolean>>(),a,inner);let localInner=mapGet(outer,a).value;localInner=mapDelete(localInner,b);
 const arrays:Array<Map<Types.E$N,Types.Packet$N>>=[packets];let picked=arrayRead(arrays,0).value;picked=mapDelete(picked,a);const copied=Copy$N(saved);
 return [uint64(len(table)),uint64(len(first)),mapGet(first,a).value,gotA.ok?1:0,gotA.value,gotB.ok?1:0,gotB.value,missing.ok?1:0,missing.value,mapGet(replaced,a).value,
 uint64(len(deleted)),mapHas(deleted,b)?1:0,uint64(keys.length),uint64(enumValue(arrayRead(keys,0).value)),uint64(enumValue(arrayRead(keys,keys.length-1).value)),sum,uint64(entries.length),mapGet(round,a).value,mapGet(constructed,b).value,
 bulk.ok?1:0,uint64(len(bulk.value)),mapGet(bulk.value,a).value,mapGet(bulk.value,b).value,mapGet(merged,a).value,mapGet(merged,b).value,mismatch.ok?1:0,uint64(len(mismatch.value)),visited,total,uint64(len(iteration)),mapGet(saved,a).value,mapGet(saved,b).value,
 uint64(enumValue(mapGet(enumValues,a).value)),missingEnum.ok?1:0,uint64(enumValue(missingEnum.value)),mapGet(words,a).value==text?1:0,uint64(len(mapGet(words,a).value)),uint64(len(mapGet(changed,a).value)),noWord.ok?1:0,uint64(len(noWord.value)),
 uint64(enumValue(original.key)),arrayRead(original.values,0).value==text?1:0,original.run!=null?1:0,local.run==null?1:0,uint64(original.values.length),uint64(noPacket.values.length),noPacket.run==null?1:0,uint64(enumValue(noPacket.key)),uint64(enumValue(called)),
 mapGet(mapGet(outer,a).value,b).value?1:0,uint64(len(localInner)),uint64(len(mapGet(outer,absent).value)),uint64(len(arrayRead(arrays,0).value)),uint64(len(picked)),uint64(len(copied)),mapGet(copied,a).value];}
`))
		fmt.Fprintf(&main, "...Core.Run%s(x,y),", p.name)
	}
	core.WriteString(`import cpp {Reset,Step,Trace,Calls} from "enums";export function Effects():[8]uint64{Reset();const m=mapSet(mapSet(new Map<Types.EU8,uint64>(),Step(uint8(1)),uint64(enumValue(Step(uint8(2))))),Step(uint8(3)),uint64(enumValue(Step(uint8(4)))));const trace=Trace();const calls=Calls();const got=mapGet(m,Step(uint8(1)));const removed=mapDelete(m,Step(uint8(3)));return [trace,calls,got.ok?1:0,got.value,uint64(len(removed)),mapHas(removed,enumFromValue<Types.EU8>(uint8(3)))?1:0,Trace(),Calls()];}`)
	main.WriteString(`...Core.Effects()];}function result():int64{return 42;}`)
	return map[string]string{"types.kirsrc": types.String(), "core.kirsrc": core.String(), "main.kirsrc": main.String()}
}
