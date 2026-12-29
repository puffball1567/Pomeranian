package cppfrontendtest

import (
	"fmt"
	"strings"
)

func mapEntriesSource(profiles []mapSnapshotProfile) string {
	var source strings.Builder
	for _, p := range profiles {
		fmt.Fprintf(&source, `function Entries%d(seed:uint64,n:uint32):{original:Map<%s,%s>,roundtrip:Map<%s,%s>,changed:Map<%s,%s>,snapshot:Array<{key:%s,value:%s}>}{
const missing=true;const all:Array<{key:%s,value:%s}> = [`, p.id, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name)
		for i := 0; i < 5; i++ {
			if i > 0 {
				source.WriteByte(',')
			}
			fmt.Fprintf(&source, "{value:%s,key:%s}", p.value.items[i], p.key.items[i])
		}
		fmt.Fprintf(&source, `];let entries=slice(all,0,int64(n));let original=mapFromEntries(entries);const snapshot=mapEntries(original);const roundtrip=mapFromEntries(snapshot);
entries=arrayWrite(entries,0,{key:%s,value:%s}).value;original=mapSet(original,%s,%s);original=mapDelete(original,%s);
const changed=mapFromEntries(entries);return {original,roundtrip,changed,snapshot};}
`, p.key.items[4], p.value.needle, p.key.items[0], p.value.needle, p.key.items[1])
	}
	source.WriteString("function result():int64{return 0;}")
	return source.String()
}

// Native profiles cover every supported key and value family without claiming
// that this smaller runtime matrix exhausts all 120 checked signatures.
func mapEntriesNativeProfiles() []mapSnapshotProfile {
	var profiles []mapSnapshotProfile
	for _, p := range mapSnapshotProfiles() {
		if p.key.name == "string" || p.value.name == "float64" {
			profiles = append(profiles, p)
		}
	}
	return profiles
}

func mapEntriesExpected(p mapSnapshotProfile, row mapSnapshotInput) []map[any]collectionValue {
	keys, values := p.key.values(row.seed), p.value.values(row.seed)
	original, saved, changed := map[any]collectionValue{}, map[any]collectionValue{}, map[any]collectionValue{}
	for i := uint32(0); i < row.n; i++ {
		original[keys[i].value] = values[i]
		saved[keys[i].value] = values[i]
		if i == 0 {
			changed[keys[4].value] = p.value.find(row.seed, true)
		} else {
			changed[keys[i].value] = values[i]
		}
	}
	original[keys[0].value] = p.value.find(row.seed, true)
	delete(original, keys[1].value)
	return []map[any]collectionValue{original, saved, changed, saved}
}

const mapEntriesEffectsSource = `
function Mark(n:int64):int64{return n;}function Trace():uint64{return 0;}function Reset():void{}
function Input(n:int64):Map<string,string>{Mark(1);let m=new Map<string,string>();if(n>0){m=mapSet(m,"a\0🐱","first-owned-012345678901234567890");}if(n>1){m=mapSet(m,"b","tail");}return m;}
function Values(n:int64):Array<{key:string,value:string}>{Mark(2);const xs:Array<{key:string,value:string}> = [{key:"a",value:"first-owned-012345678901234567890"},{key:"a",value:"last"},{key:"b",value:"tail"}];return slice(xs,0,n);}
function Ordered(n:int64):uint64{Reset();const xs=mapEntries(Input(n));const m=mapFromEntries(Values(n));return Trace()*uint64(100)+uint64(xs.length*10+len(m));}
function Visit(n:int64):int64{let m=Input(n);let total=0;for(const {key,value} of mapEntries(m)){total+=len(key)+len(value);m=mapDelete(m,key);}return total+len(m)*100;}
function Drop(n:int64,flag:boolean):int64{const m=Input(n);const xs=mapEntries(m);mapEntries(m);mapFromEntries(xs);const drop=(x:Array<{key:string,value:string}>):void=>mapFromEntries(x);drop(xs);flag?mapEntries(m):mapEntries(m);return len(mapFromEntries(xs));}
function Owned(owner:Box<int64>):Array<{key:int64,value:int64}>{boxWrite(owner,boxRead(owner)+1);return [{key:1,value:boxRead(owner)}];}
function Owner():int64{let owner:Box<int64>=box(0);const m=mapFromEntries(Owned(owner));return boxRead(owner)*10+mapGet(m,1).value;}
function Taken(owner:Box<int64>):Map<int64,int64>{let taken=owner;let m=new Map<int64,int64>();return mapSet(m,1,boxRead(taken));}
function Consume():int64{let owner:Box<int64>=box(9);const xs=mapEntries(Taken(owner));return arrayRead(xs,0).value.value;}
function Shadow():int64{const mapEntries=(n:int64):int64=>n+1;const mapFromEntries=(n:int64):int64=>n+2;return mapEntries(3)+mapFromEntries(4);}
function result():int64{return 0;}`
