package cppfrontendtest

import (
	"fmt"
	"strings"
)

const nestedMapPacket = `{history:Array<Map<string,T>>,table:Map<string,Array<T>>,value:T}`
const nestedMapResult = `{packets:Array<` + nestedMapPacket + `>,rows:[7]Array<Map<string,T>>,leaves:[9]Map<string,T>,trees:[2]Map<string,Map<string,T>>,flags:[6]boolean}`
const nestedMapTemplate = `
export function Stage<T extends comparable>(v:T):Map<string,T>{return mapSet(new Map<string,T>(),"leaf",v);}
export function Empty<T extends comparable>(v:T):Map<string,T>{return new Map<string,T>();}
export function Clone<T extends comparable>(v:Map<string,T>):Map<string,T>{return v;}
export function Double<T extends comparable>(v:Map<string,T>):[2]Map<string,T>{return [v,v];}
export function Merge<T extends comparable>(a:Map<string,T>,b:Map<string,T>):Map<string,T>{return mapMerge(a,b);}
export function CopyPacket<T extends comparable>(v:$P):$P{return v;}
export function Change<T extends comparable>(v:$P,replacement:T):$P{let local=v;const row=mapGet(local.table,"row").value;local.table=mapSet(local.table,"row",arrayWrite(row,0,replacement).value);local.history=arrayWrite(local.history,0,mapSet(arrayRead(local.history,0).value,"leaf",replacement)).value;local.value=replacement;return local;}
export function Checked<T extends comparable>(keys:Array<string>,values:Array<T>):{ok:boolean,value:Map<string,T>}{return mapFromArrays(keys,values);}
export function Observe<T extends comparable>(a:T,b:T,flag:boolean):$R{
 const leafA=Stage(a);const leafB=Stage(b);const packet:$P={history:[leafA,leafB],table:mapSet(new Map<string,Array<T>>(),"row",[a,b]),value:a};
 const copied=CopyPacket(packet);const changed=Change(copied,b);const saved=packet;const capture=():$P=>saved;
 const stored=mapSet(new Map<string,$P>(),"packet",packet);const missing=mapGet(stored,"missing");
 const ragged:Array<Array<Map<string,T>>>=[[leafA,leafB],[],[leafA]];const flattened=flat(ragged);const mapped=map(flattened,Clone<T>);const selected=filter(flattened,(v:Map<string,T>,i:int64):boolean=>i%2==0);const doubled=flatMap(flattened,Double<T>);const ordered=toSortedBy(flattened,(v:Map<string,T>):int64=>len(v));const joined=concat(flattened,[leafB]);const zero:[0]Map<string,T>=[];const empty=filter(zero,(v:Map<string,T>):boolean=>true);
 const reduced=reduce(flattened,Merge<T>,new Map<string,T>());const fixed=[leafA,leafB];const read=arrayRead(fixed,int8(0));const failed=arrayWrite(fixed,uint64(-1),leafB);
 const factories=mapSet(new Map<boolean,(v:T)=>Map<string,T>>(),true,flag?Stage<T>:Empty<T>);const picked=(mapGet(factories,true).value??Stage<T>)(a);const fallback=(mapGet(factories,false).value??Stage<T>)(b);
 const checked=Checked<T>(["leaf","leaf"],[a,b]);const wrong=Checked<T>(["leaf"],[]);const tree=mapSet(new Map<string,Map<string,T>>(),"inside",leafA);const nextTree=mapSet(tree,"inside",leafB);const absent=mapGet(tree,"absent");const packets:Array<$P>=[packet,copied,changed,capture(),missing.value];
 return {packets:map(packets,CopyPacket<T>),rows:[flattened,mapped,selected,doubled,ordered,joined,empty],leaves:[mapGet(tree,"inside").value,absent.value,reduced,Clone(arrayRead(capture().history,1).value),read.value,picked,fallback,checked.value,wrong.value],trees:[tree,nextTree],flags:[missing.ok,read.ok,failed.ok,checked.ok,wrong.ok,absent.ok]};
}
`

func nestedMapCore() string {
	return strings.NewReplacer("$P", nestedMapPacket, "$R", nestedMapResult).Replace(nestedMapTemplate)
}
func nestedMapFiles() map[string]string {
	var s strings.Builder
	s.WriteString(`import * as API from "./api.kirsrc";`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&s, `function Run%s(x:uint64,y:uint64,flag:boolean):%s{const a:%s=%s;const b:%s=%s;return API.Observe(a,b,flag);}`, f.name, strings.ReplaceAll(nestedMapResult, "T", f.name), f.name, strings.ReplaceAll(f.items[0], "seed", "x"), f.name, strings.ReplaceAll(f.items[0], "seed", "y"))
	}
	s.WriteString(`function result():int64{const inner=API.Stage<int64>(42);const outer=mapSet(new Map<string,Map<string,int64>>(),"inside",inner);return mapGet(mapGet(outer,"inside").value,"leaf").value;}`)
	return map[string]string{"core.kirsrc": nestedMapCore(), "api.kirsrc": `export * from "./core.kirsrc";`, "main.kirsrc": s.String()}
}

const nestedMapWriterCPP = `
template<typename T> static void WriteLeaf(const std::unordered_map<std::string,T>& table){const auto it=table.find("leaf");std::cout<<table.size()<<' '<<(it!=table.end())<<' ';if(it!=table.end())WriteValue(it->second);else WriteValue(T{});}
template<typename T> static void WriteRowTable(const std::unordered_map<std::string,std::vector<T>>& table){const auto it=table.find("row");std::cout<<table.size()<<' '<<(it!=table.end())<<' ';if(it!=table.end())WriteValues(it->second);else WriteValues(std::vector<T>{});}
template<typename P> static void WritePacket(const P& p){std::cout<<p.F0.size()<<' ';for(const auto& row:p.F0)WriteLeaf(row);WriteRowTable(p.F1);WriteValue(p.F2);}
template<typename T> static void WriteTree(const std::unordered_map<std::string,std::unordered_map<std::string,T>>& tree){const auto it=tree.find("inside");std::cout<<tree.size()<<' '<<(it!=tree.end())<<' ';if(it!=tree.end())WriteLeaf(it->second);else WriteLeaf(std::unordered_map<std::string,T>{});}
`
