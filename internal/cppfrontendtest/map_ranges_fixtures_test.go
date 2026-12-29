package cppfrontendtest

import (
	"fmt"
	"strings"
)

func mapRangesSource(profiles []mapSnapshotProfile, explicit bool) string {
	var source strings.Builder
	for _, p := range profiles {
		var items []string
		for i := 0; i < 5; i++ {
			value := p.value.items[i]
			if i == 2 {
				value = p.value.needle
			}
			items = append(items, fmt.Sprintf("{value:%s,key:%s}", value, p.key.items[i]))
		}
		entry := "{key:" + p.key.name + ",value:" + p.value.name + "}"
		table := "Map<" + p.key.name + "," + p.value.name + ">"
		constructor, receiver := "new "+table+"(entries)", "table"
		if explicit {
			constructor, receiver = "mapFromEntries(entries)", "mapEntries(table)"
		}
		fmt.Fprintf(&source, `function Range%d(seed:uint64,n:uint32):{input:Array<%s>,built:%s,after:%s,rebuilt:%s,literal:%s,visited:Array<%s>}{
const missing=true;const all:Array<%s> = [%s];let entries=slice(all,0,int64(n));let table=%s;const built=table;let visited:Array<%s> = [];
for(const entry of %s){visited=append(visited,entry);table=mapDelete(table,entry.key);table=mapSet(table,entry.key,%s);}
entries=arrayWrite(entries,0,{key:%s,value:%s}).value;
const literal=new %s([%s]);return {input:entries,built,after:table,rebuilt:mapFromEntries(visited),literal,visited};}
`, p.id, entry, table, table, table, table, entry, entry, strings.Join(items, ","), constructor, entry, receiver, p.value.needle, p.key.items[4], p.value.needle, table, strings.Join(items, ","))
	}
	source.WriteString("function result():int64{return 0;}")
	return source.String()
}

type mapRangeEntry struct{ key, value collectionValue }

// The reference uses ordinary Go assignment and range. Normalization belongs
// only to observations; the source API does not promise an iteration order.
func mapRangesExpected(p mapSnapshotProfile, row mapSnapshotInput) ([]mapRangeEntry, []map[any]collectionValue) {
	keys, values := p.key.values(row.seed), p.value.values(row.seed)
	values[2] = p.value.find(row.seed, true)
	all, built, after := map[any]collectionValue{}, map[any]collectionValue{}, map[any]collectionValue{}
	var input []mapRangeEntry
	for i := 0; i < 5; i++ {
		all[keys[i].value] = values[i]
		if uint32(i) < row.n {
			built[keys[i].value] = values[i]
			input = append(input, mapRangeEntry{keys[i], values[i]})
		}
	}
	for key := range built {
		after[key] = p.value.find(row.seed, true)
	}
	if len(input) > 0 {
		input[0] = mapRangeEntry{keys[4], p.value.find(row.seed, true)}
	}
	return input, []map[any]collectionValue{built, after, built, all, built}
}

const mapRangesEffectsSource = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Entries(n:int64):Array<{key:string,value:string}>{Mark(2);const xs:Array<{key:string,value:string}> = [{key:"a\0🐱",value:"first-owned-012345678901234567890"},{key:"b",value:"second-owned-012345678901234567890"},{key:"c",value:"tail"}];return slice(xs,0,n);}
function Make(n:int64):Map<string,string>{Mark(1);return new Map<string,string>(Entries(n));}
function Construct(n:int64):uint64{Reset();const table=new Map<string,string>(Entries(n));return Trace()*uint64(100)+uint64(len(table));}
function Visit(n:int64):uint64{Reset();let table=Make(n);let hits=0;for(const {key,value} of table){Mark(3);hits++;table=mapDelete(table,key);}return Trace()*uint64(1000)+uint64(hits*10+len(table));}
function Breaks(n:int64):uint64{Reset();let hits=0;outer:for(const entry of Make(n)){for(const other of Make(n)){Mark(3);hits++;if(hits==2){break outer;}continue;}}return Trace()*uint64(100)+uint64(hits);}
function Mutable(n:int64):int64{const table=Make(n);let hits=0;for(let {key,value} of table){key="changed";value="";hits+=len(key)+len(value);continue;}return hits*100+len(table);}
function Early(n:int64):int64{for(const entry of Make(n)){return 7;}return 0;}
function Indexed(n:int64):int64{let score=0;for(const [i,{key,value}] of mapEntries(Make(n)).entries()){score+=i;}return score;}
function Drop(n:int64,flag:boolean):int64{const xs=Entries(n);new Map<string,string>(xs);const drop=(entries:Array<{key:string,value:string}>):void=>new Map<string,string>(entries);drop(xs);flag?new Map<string,string>(xs):new Map<string,string>([]);return len(new Map<string,string>(xs));}
function Borrow(owner:Box<int64>):Map<int64,int64>{boxWrite(owner,boxRead(owner)+1);return new Map<int64,int64>([{key:1,value:boxRead(owner)}]);}
function Owner():int64{let owner:Box<int64>=box(0);let sum=0;for(const entry of Borrow(owner)){sum+=entry.value;}return boxRead(owner)*10+sum;}
function Take(owner:Box<int64>):Map<int64,int64>{let taken=owner;return new Map<int64,int64>([{key:1,value:boxRead(taken)}]);}
function Consume():int64{let owner:Box<int64>=box(9);let sum=0;for(const entry of Take(owner)){sum+=entry.value;}return sum;}
function Narrow():int64{const a=new Map<int8,uint8>([{value:255,key:-128},{key:-128,value:1}]);const b=new Map<boolean,string>([]);return int64(mapGet(a,-128).value)+len(b);}
function result():int64{return 0;}`

func mapRangesEffectsExpected(n int, flag bool) string {
	size := min(n, 3)
	trace := uint64(12)
	for i := 0; i < size; i++ {
		trace = trace*10 + 3
	}
	outer := uint64(12)
	hits := 0
	for i := 0; i < size; i++ {
		outer = outer*100 + 12
		for j := 0; j < size; j++ {
			outer = outer*10 + 3
			hits++
			if hits == 2 {
				break
			}
		}
		if hits == 2 {
			break
		}
	}
	early := 0
	if size > 0 {
		early = 7
	}
	return fmt.Sprintln(200+size, trace*1000+uint64(size*10), outer*100+uint64(hits), size*700+size, early, size*(size-1)/2, size, 11, 9, 1)
}
