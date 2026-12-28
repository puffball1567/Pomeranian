package cppfrontendtest

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

type mapSnapshotProfile struct {
	id         int
	key, value collectionFixture
}

func mapSnapshotProfiles() []mapSnapshotProfile {
	var profiles []mapSnapshotProfile
	for _, k := range collectionFixtures() {
		if k.name == "float32" || k.name == "float64" {
			continue
		}
		for _, v := range collectionFixtures() {
			profiles = append(profiles, mapSnapshotProfile{len(profiles), k, v})
		}
	}
	return profiles
}

func mapSnapshotsSource(profiles []mapSnapshotProfile) string {
	var source strings.Builder
	for _, p := range profiles {
		fmt.Fprintf(&source, "function Snap%d(seed:uint64,n:uint32):{keys:Array<%s>,values:Array<%s>,nextKeys:Array<%s>,nextValues:Array<%s>}{let table=new Map<%s,%s>();", p.id, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name)
		for i := 0; i < 5; i++ {
			fmt.Fprintf(&source, "if(n>%d){table=mapSet(table,%s,%s);}", i, p.key.items[i], p.value.items[i])
		}
		fmt.Fprintf(&source, "const keys=mapKeys(table);const values=mapValues(table);const missing=true;table=mapSet(table,%s,%s);table=mapDelete(table,%s);return {keys,values,nextKeys:mapKeys(table),nextValues:mapValues(table)};}\n", p.key.items[0], p.value.needle, p.key.items[1])
	}
	source.WriteString("function result():int64{return 0;}")
	return source.String()
}

type mapSnapshotInput struct {
	seed uint64
	n    uint32
}

func mapSnapshotInputs() []mapSnapshotInput {
	seen := map[mapSnapshotInput]bool{}
	var rows []mapSnapshotInput
	add := func(row mapSnapshotInput) {
		if !seen[row] {
			seen[row] = true
			rows = append(rows, row)
		}
	}
	for _, seed := range []uint64{0, 1, ^uint64(0), 1 << 63, 0x7fc01234, 0xff800000, 0x7ff8000000001234, 0xfff0000000000000} {
		for n := uint32(0); n <= 5; n++ {
			add(mapSnapshotInput{seed, n})
		}
	}
	rng := rand.New(rand.NewSource(923581))
	for len(rows) < 96 {
		add(mapSnapshotInput{rng.Uint64(), uint32(rng.Intn(6))})
	}
	return rows
}

// Independent Go maps model replacement/deletion. Order is normalized only by
// the test protocol, not by the source API or its generated implementation.
func mapSnapshotExpected(profile mapSnapshotProfile, row mapSnapshotInput) [][]collectionValue {
	keys, values := profile.key.values(row.seed), profile.value.values(row.seed)
	table := map[any]collectionValue{}
	for i := uint32(0); i < row.n; i++ {
		table[keys[i].value] = values[i]
	}
	snapshot := func() ([]collectionValue, []collectionValue) {
		var a, b []collectionValue
		for key, val := range table {
			a = append(a, collectionToken(key))
			b = append(b, val)
		}
		return canonicalSnapshot(a), canonicalSnapshot(b)
	}
	a, b := snapshot()
	table[keys[0].value] = profile.value.find(row.seed, true)
	delete(table, keys[1].value)
	c, d := snapshot()
	return [][]collectionValue{a, b, c, d}
}

func canonicalSnapshot(values []collectionValue) []collectionValue {
	copy := handwrittenGenericCopy(values)
	sort.Slice(copy, func(i, j int) bool {
		if a, ok := copy[i].value.(string); ok {
			return a < copy[j].value.(string)
		}
		a, err := strconv.ParseUint(copy[i].token, 10, 64)
		if err != nil {
			panic(err)
		}
		b, err := strconv.ParseUint(copy[j].token, 10, 64)
		if err != nil {
			panic(err)
		}
		return a < b
	})
	return copy
}

const mapSnapshotsCanonicalCPP = `
template<typename T> static void WriteCanonical(const std::vector<T>& values){
 if constexpr(std::is_same_v<T,std::string>){auto sorted=values;std::sort(sorted.begin(),sorted.end());WriteValues(sorted);}
 else{std::vector<std::uint64_t> bits;for(T value:values){if constexpr(std::is_same_v<T,float>)bits.push_back(std::bit_cast<std::uint32_t>(value));else if constexpr(std::is_same_v<T,double>)bits.push_back(std::bit_cast<std::uint64_t>(value));else bits.push_back(static_cast<std::uint64_t>(value));}std::sort(bits.begin(),bits.end());WriteValues(bits);}
}
`

const mapSnapshotsEffectsSource = `
function Mark(n:int64):int64{return n;}
function Trace():uint64{return 0;}
function Reset():void{}
function Input(n:int64):Map<string,string>{Mark(1);let table=new Map<string,string>();if(n>0){table=mapSet(table,"first\0🐱","owned\0🐱-012345678901234567890");}if(n>1){table=mapSet(table,"","tail-owned-012345678901234567890");}return table;}
function Ordered(n:int64):uint64{Reset();const keys=mapKeys(Input(n));const values=mapValues(Input(n));return Trace()*uint64(100)+uint64(keys.length*10+values.length);}
function Identity():int64{
 let table=new Map<string,string>();table=mapSet(table,"a","original-owned-012345678901234567890");
 const keys=mapKeys(table);const values=mapValues(table);const changedKeys=arrayWrite(keys,0,"changed").value;const changedValues=arrayWrite(values,0,"changed-owned-012345678901234567890").value;
 const saved=table;table=mapSet(table,"a","next-owned-012345678901234567890");table=mapSet(table,"b","other");table=mapDelete(table,"a");
 return len(arrayRead(keys,0).value)+len(arrayRead(values,0).value)+len(arrayRead(changedKeys,0).value)+len(arrayRead(changedValues,0).value)+len(mapGet(saved,"a").value)+len(mapGet(table,"b").value)+len(table)*100;
}
function Visit(n:int64):int64{
 let table=Input(n);const saved=table;let score=0;
 for(const key of toSorted(mapKeys(table))){score=score*7+len(key)+len(mapGet(saved,key).value);table=mapDelete(table,key);}
 const values=mapValues(saved);const mapped=map(values,(text:string):int64=>len(text));let total=0;for(const count of mapped){total+=count;}
 return score+total+len(table)*1000;
}
function Discard(n:int64,flag:boolean):int64{
 const table=Input(n);mapKeys(table);mapValues(table);mapGet(table,"");mapHas(table,"");mapSet(table,"new","discarded-owned-012345678901234567890");mapDelete(table,"");
 const drop=(m:Map<string,string>):void=>mapValues(m);drop(table);flag?mapKeys(table):mapValues(table);flag&&mapHas(table,"");return len(table);
}
function OwnerInput(owner:Box<int64>):Map<int64,int64>{boxWrite(owner,boxRead(owner)+1);let table=new Map<int64,int64>();return mapSet(table,7,boxRead(owner));}
function Owner():int64{let owner:Box<int64>=box(0);const keys=mapKeys(OwnerInput(owner));const values=mapValues(OwnerInput(owner));return boxRead(owner)*100+arrayRead(keys,0).value*10+arrayRead(values,0).value;}
function ConsumeInput(owner:Box<int64>):Map<int64,int64>{let taken=owner;let table=new Map<int64,int64>();return mapSet(table,7,boxRead(taken));}
function Consume():int64{let owner:Box<int64>=box(9);const values=mapValues(ConsumeInput(owner));return arrayRead(values,0).value;}
function Apply(table:Map<string,string>,f:(m:Map<string,string>)=>Array<string>):Array<string>{return f(table);}
function Callback(n:int64):int64{const collect=(m:Map<string,string>):Array<string> => mapValues(m);const values=Apply(Input(n),collect);return values.length;}
function result():int64{return 0;}`

func mapSnapshotsVisitExpected(n int) int {
	table := map[string]string{}
	if n > 0 {
		table["first\x00🐱"] = "owned\x00🐱-012345678901234567890"
	}
	if n > 1 {
		table[""] = "tail-owned-012345678901234567890"
	}
	var keys []string
	total := 0
	for key, val := range table {
		keys = append(keys, key)
		total += len(val)
	}
	sort.Strings(keys)
	score := 0
	for _, key := range keys {
		score = score*7 + len(key) + len(table[key])
	}
	return score + total
}
