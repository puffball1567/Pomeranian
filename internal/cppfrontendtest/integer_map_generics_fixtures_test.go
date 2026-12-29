package cppfrontendtest

import (
	"fmt"
	"strings"
)

const integerMapOperations = `
export function Empty<K extends integer=int64,V extends comparable=string,U extends integer=K>():Map<U,V>{return new Map<U,V>();}
export function Put<K extends integer,V extends comparable>(m:Map<K,V>,k:K,v:V):Map<K,V>{return mapSet(m,k,v);}
export function Get<K extends integer,V extends comparable>(m:Map<K,V>,k:K):{ok:boolean,value:V}{return mapGet(m,k);}
export function Has<K extends integer,V extends comparable>(m:Map<K,V>,k:K):boolean{return mapHas(m,k);}
export function Remove<K extends integer,V extends comparable>(m:Map<K,V>,k:K):Map<K,V>{return mapDelete(m,k);}
export function Merge<K extends integer,V extends comparable>(a:Map<K,V>,b:Map<K,V>):Map<K,V>{return mapMerge(a,b);}
export function Keys<K extends integer,V extends comparable>(m:Map<K,V>):Array<K>{return toSorted(mapKeys(m));}
export function Entries<K extends integer,V extends comparable>(m:Map<K,V>):Array<{key:K,value:V}>{return mapEntries(m);}
export function Restore<K extends integer,V extends comparable>(entries:Array<{key:K,value:V}>):Map<K,V>{return new Map<K,V>(entries);}
export function Build<K extends integer,V extends comparable>(keys:Array<K>,values:Array<V>):{ok:boolean,value:Map<K,V>}{return mapFromArrays(keys,values);}
export function Fixed<K extends integer>(keys:[3]K):[3]K{return toSorted(keys);}
export function Forward<K extends integer>(m:Map<K,string>,k:K):Map<K,string>{const put:(m:Map<K,string>,k:K,v:string)=>Map<K,string>=Put<K,string>;return put(m,k,"forward");}
export function Nested<K extends integer>(k:K,v:string):Map<K,Map<K,string>>{return mapSet(new Map<K,Map<K,string>>(),k,Put(Empty<K,string>(),k,v));}
export function Defaults<K extends integer=int64,T=Map<K,string>>():Array<T>{return [];}
export function Signed<K extends signedInteger>(m:Map<K,string>,k:K):Map<K,string>{return Forward(m,k);}
export function Unsigned<K extends unsignedInteger>(m:Map<K,string>,k:K):Map<K,string>{return Forward(m,k);}
`

func integerMapGenericFiles() map[string]string {
	var main, core strings.Builder
	core.WriteString(`import * as API from "./api.kirsrc";`)
	main.WriteString(`import * as Core from "./core.kirsrc";function Evaluate(x:uint64,y:uint64):[320]uint64{return [`)
	for i, p := range enumProfiles {
		narrow := "Signed"
		if i >= 4 {
			narrow = "Unsigned"
		}
		text := strings.NewReplacer("$NARROW", narrow, "$T", p.source, "$N", p.name).Replace(`
export function Run$N(x:uint64,y:uint64):[40]uint64{
 const a=$T(x);const b=$T(y);let c:$T=a+$T(1);if(c==b){c+=$T(1);}
 const text="\0owned-012345678901234567890"+formatInteger(x);const other="second"+formatInteger(y);
 const put:(m:Map<$T,string>,k:$T,v:string)=>Map<$T,string>=API.Put;
 const first=put(API.Empty<$T,string>(),a,text);const table=API.Put(first,b,other);const saved=table;
 const got=API.Get(table,a);const missing=API.Get(table,c);const changed=API.Put(table,a,"changed");const removed=API.Remove(changed,b);
 const keys=API.Keys(table);const fixed=API.Fixed([c,b,a]);const entries=API.Entries(table);const restored=API.Restore(entries);
 const bulk=API.Build<$T,string>([a,b,a],["one","two","three"]);const mismatch=API.Build<$T,string>([a,b],[]);const merged=API.Merge(table,bulk.value);
 let iteration=table;let visited:uint64=0;let bytes:uint64=0;for(const entry of iteration){visited++;if(visited>uint64(2)){break;}bytes+=uint64(len(entry.value));iteration=API.Remove(iteration,entry.key);}
 const nested=API.Nested(a,text);let local=mapGet(nested,a).value;local=API.Remove(local,a);const lists:Array<Map<$T,string>>=[table];let picked=arrayRead(lists,0).value;picked=API.Remove(picked,a);
 const forwarded=API.Forward(table,a);const narrowed=API.$NARROW(table,b);const bools=API.Put(API.Empty<$T,boolean>(),a,true);const pairs=API.Put(API.Empty<$T,[2]string>(),a,[text,other]);
 return [uint64(len(table)),uint64(len(first)),API.Get(first,a).value==text?1:0,got.ok?1:0,got.value==(a==b?other:text)?1:0,missing.ok?1:0,uint64(len(missing.value)),API.Get(changed,a).value=="changed"?1:0,uint64(len(removed)),API.Has(removed,b)?1:0,
 uint64(keys.length),uint64(arrayRead(keys,0).value),uint64(arrayRead(keys,keys.length-1).value),uint64(fixed[0]),uint64(fixed[1]),uint64(fixed[2]),uint64(entries.length),API.Get(restored,a).value==got.value?1:0,
 bulk.ok?1:0,API.Get(bulk.value,a).value=="three"?1:0,API.Get(bulk.value,b).value==(a==b?"three":"two")?1:0,mismatch.ok?1:0,uint64(len(mismatch.value)),API.Get(merged,a).value=="three"?1:0,visited,bytes,uint64(len(iteration)),API.Get(saved,a).value==got.value?1:0,
 mapGet(mapGet(nested,a).value,a).value==text?1:0,uint64(len(local)),uint64(len(arrayRead(lists,0).value)),uint64(len(picked)),API.Get(forwarded,a).value=="forward"?1:0,API.Get(narrowed,b).value=="forward"?1:0,API.Get(bools,a).value?1:0,API.Get(pairs,a).value[0]==text?1:0,
 uint64(API.Defaults<$T>().length),uint64(len(API.Empty<$T,string>())),uint64(len(API.Empty())),uint64(API.Defaults().length)];}
`)
		core.WriteString(text)
		fmt.Fprintf(&main, "...Core.Run%s(x,y),", p.name)
	}
	main.WriteString(`];}function result():int64{return 42;}`)
	return map[string]string{"operations.kirsrc": integerMapOperations, "api.kirsrc": `export * from "./operations.kirsrc";`, "core.kirsrc": core.String(), "main.kirsrc": main.String()}
}
