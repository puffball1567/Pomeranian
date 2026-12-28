package cppfrontendtest

import (
	"fmt"
	"strings"
)

func mapBulkSource(profiles []mapSnapshotProfile) string {
	var source strings.Builder
	for _, p := range profiles {
		fmt.Fprintf(&source, `function Bulk%d(seed:uint64,n:uint32,m:uint32):{ok:boolean,checked:Map<%s,%s>,base:Map<%s,%s>,right:Map<%s,%s>,merged:Map<%s,%s>,self:Map<%s,%s>}{
const missing=true;const allKeys:Array<%s> = [%s];const allValues:Array<%s> = [%s];
const keys=slice(allKeys,0,int64(n));const values=slice(allValues,0,int64(m));
const checked=mapFromArrays(keys,values);const base=mapFromArrays(keys,slice(allValues,0,int64(n))).value;
let right=new Map<%s,%s>();right=mapSet(right,%s,%s);right=mapSet(right,%s,%s);
const merged=mapMerge(base,right);let self=merged;self=mapMerge(self,self);
return {ok:checked.ok,checked:checked.value,base,right,merged,self};}
`, p.id, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name,
			p.key.name, strings.Join(p.key.items, ","), p.value.name, strings.Join(p.value.items, ","),
			p.key.name, p.value.name, p.key.items[0], p.value.needle, p.key.items[4], p.value.items[1])
	}
	source.WriteString("function result():int64{return 0;}")
	return source.String()
}

type mapBulkInput struct {
	seed uint64
	n, m uint32
}

func mapBulkInputs() []mapBulkInput {
	var rows []mapBulkInput
	for _, row := range mapSnapshotInputs() {
		rows = append(rows, mapBulkInput{row.seed, row.n, row.n}, mapBulkInput{row.seed, row.n, (row.n + 1) % 6})
	}
	return rows
}

// This reference uses ordinary Go map construction and assignment rather than
// the KIR emitter. The observation protocol orders keys, never the source API.
func mapBulkExpected(p mapSnapshotProfile, row mapBulkInput) (bool, []map[any]collectionValue) {
	keys, values := p.key.values(row.seed), p.value.values(row.seed)
	checked, base, right := map[any]collectionValue{}, map[any]collectionValue{}, map[any]collectionValue{}
	for i := uint32(0); i < row.n; i++ {
		base[keys[i].value] = values[i]
	}
	if row.n == row.m {
		for key, value := range base {
			checked[key] = value
		}
	}
	right[keys[0].value] = p.value.find(row.seed, true)
	right[keys[4].value] = values[1]
	merged := map[any]collectionValue{}
	for key, value := range base {
		merged[key] = value
	}
	for key, value := range right {
		merged[key] = value
	}
	self := map[any]collectionValue{}
	for key, value := range merged {
		self[key] = value
	}
	return row.n == row.m, []map[any]collectionValue{checked, base, right, merged, self}
}

func writeMapBulk(out *strings.Builder, table map[any]collectionValue) {
	var keys []collectionValue
	for key := range table {
		keys = append(keys, collectionToken(key))
	}
	fmt.Fprint(out, len(keys), " ")
	for _, key := range canonicalSnapshot(keys) {
		fmt.Fprint(out, key.token, " ", table[key.value].token, " ")
	}
}

const mapBulkWriterCPP = `
template<typename K,typename V> static void WriteMap(const std::unordered_map<K,V>& table){
 std::cout<<table.size()<<' ';
 if constexpr(std::is_same_v<K,std::string>){std::vector<K> keys;for(const auto& item:table)keys.push_back(item.first);std::sort(keys.begin(),keys.end());for(const auto& key:keys){WriteValue(key);WriteValue(table.at(key));}}
 else{std::vector<std::pair<std::uint64_t,V>> items;for(const auto& item:table)items.emplace_back(static_cast<std::uint64_t>(item.first),item.second);std::sort(items.begin(),items.end(),[](const auto& a,const auto& b){return a.first<b.first;});for(const auto& item:items){WriteValue(item.first);WriteValue(item.second);}}
}
`

const mapBulkEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Keys(n:int64):Array<string>{Mark(1);const all:Array<string> = ["a\0🐱","b","a\0🐱"];return slice(all,0,n);}
function Values(n:int64):Array<string>{Mark(2);const all:Array<string> = ["first-owned-012345678901234567890","second-owned-012345678901234567890","last-owned-012345678901234567890"];return slice(all,0,n);}
function Input(n:int64,tag:int64):Map<string,string>{Mark(tag);return mapFromArrays(Keys(n),Values(n)).value;}
function Ordered(n:int64,m:int64):uint64{Reset();const made=mapFromArrays(Keys(n),Values(m));const merged=mapMerge(Input(n,3),Input(m,4));return Trace()*uint64(100)+uint64(len(made.value)*10+len(merged))+(made.ok?uint64(1):uint64(0));}
function Independent():int64{
 let keys:Array<string> = ["a","a","b"];let values:Array<string> = ["first-owned-012345678901234567890","last-owned-012345678901234567890","tail"];
 const made=mapFromArrays(keys,values);let right=new Map<string,string>();right=mapSet(right,"a","replacement");const joined=mapMerge(made.value,right);const saved=joined;
 keys=arrayWrite(keys,0,"changed").value;values=arrayWrite(values,1,"changed").value;right=mapSet(right,"b","changed");let changed=mapDelete(joined,"b");changed=mapMerge(changed,right);
 return len(mapGet(made.value,"a").value)*10000+len(mapGet(saved,"a").value)*100+len(mapGet(saved,"b").value)*10+len(mapGet(changed,"b").value);
}
function Discard(flag:boolean):int64{const keys:Array<int64> = [1,1,2];const values:Array<int64> = [3,4,5];const made=mapFromArrays(keys,values).value;mapFromArrays(keys,values);mapMerge(made,made);flag?mapMerge(made,made):mapMerge(made,new Map<int64,int64>());const drop=(xs:Array<int64>):void=>mapFromArrays(xs,values);drop(keys);return len(made);}
function OwnerKeys(owner:Box<int64>):Array<int64>{boxWrite(owner,boxRead(owner)+1);const xs:Array<int64> = [boxRead(owner)];return xs;}
function OwnerValues(owner:Box<int64>):Array<int64>{boxWrite(owner,boxRead(owner)+1);const xs:Array<int64> = [boxRead(owner)];return xs;}
function Owner():int64{let keyOwner:Box<int64>=box(0);let valueOwner:Box<int64>=box(1);const table=mapFromArrays(OwnerKeys(keyOwner),OwnerValues(valueOwner)).value;return boxRead(keyOwner)*100+boxRead(valueOwner)*10+mapGet(table,1).value;}
function Consume(owner:Box<int64>):Array<int64>{let taken=owner;const xs:Array<int64> = [boxRead(taken)];return xs;}
function Taken():int64{let owner:Box<int64>=box(9);const keys:Array<int64> = [1];const table=mapFromArrays(keys,Consume(owner)).value;return mapGet(table,1).value;}
function Apply(left:Map<string,string>,right:Map<string,string>,f:(a:Map<string,string>,b:Map<string,string>)=>Map<string,string>):Map<string,string>{return f(left,right);}
function Callback(n:int64):int64{const join=(a:Map<string,string>,b:Map<string,string>):Map<string,string> => mapMerge(a,b);return len(Apply(Input(n,1),Input(3,2),join));}
function result():int64{return 0;}`

func mapBulkEffectsExpected(n, m int) uint64 {
	trace := uint64(12312412)
	size := func(count int) int {
		if count > 2 {
			return 2
		}
		return count
	}
	entries := 0
	if n == m {
		entries = size(n)
	}
	return trace*100 + uint64(entries*10+max(size(n), size(m))) + uint64(boolDigit(n == m))
}
