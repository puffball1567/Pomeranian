package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"strings"
	"testing"
)

const mapSource = `
type Table=Map<Key,Word>;
type Key=int64;
type Word=uint32;
function Make(seed:uint32,n:uint32):Table{
 let m=new Map<Key,Word>();m=mapSet(m,-7,seed);
 for(let j:uint32=0;j<n%17;j++){m=mapSet(m,int64(j)-2,seed+j);}
 return m;
}
function ParameterCopy(m:Table,k:int64):uint64{m=mapSet(m,k,99);return uint64(mapGet(m,k).value)+uint64(len(m))*3;}
function Values(seed:uint32,k:int64,n:uint32):uint64{
 let m=Make(seed,n);const original=m;const before=mapGet(m,k);
 m=mapSet(m,k,seed^165);const wrapped:{m:Table}={m:m};const boxed:[1]Table=[wrapped.m];
 const changed=mapGet(boxed[0],k);const removed=mapDelete(m,k);const unchanged=mapGet(original,k);
 const f:(m:Table,k:int64)=>uint64=ParameterCopy;
 return uint64(before.value)+uint64(changed.value)*3+uint64(unchanged.value)*5+uint64(len(m))*7
 +uint64(len(removed))*11+uint64(len(original))*13+f(original,k)*17
 +(before.ok?19:0)+(mapHas(original,k)?23:0)+(mapHas(removed,k)?29:0);
}
function Text(k:int64):int64{
 let m=new Map<string,string>();m=mapSet(m,"","empty012345678901234567890123456789");
 m=mapSet(m,"a","plain");m=mapSet(m,"a\0b","embedded012345678901234567890123456789");m=mapSet(m,"🐱","unicode");
 const key=k%5==0?"":k%5==1?"a":k%5==2?"a\0b":k%5==3?"🐱":"missing";
 const old=m;const read=mapGet(m,key);m=mapSet(m,key,"replacement012345678901234567890123456789");
 const next=mapGet(m,key);m=mapDelete(m,key);m=mapDelete(m,key);
 return len(read.value)+len(next.value)*3+len(mapGet(old,key).value)*5+len(m)*7+len(old)*11
 +(read.ok?13:0)+(mapHas(m,key)?17:0)+(mapHas(old,key)?19:0);
}
function Flags(k:int64):int64{let m=new Map<boolean,boolean>();m=mapSet(m,true,false);const old=m;const key=k%2==0;const read=mapGet(m,key);m=mapSet(m,key,true);const value=mapGet(m,key);m=mapDelete(m,true);return (read.ok?1:0)+(read.value?2:0)+(value.ok?4:0)+(value.value?8:0)+len(m)*16+len(old)*32;}
function Reals(seed:uint32,k:int64):float64{let m=new Map<int64,float32>();m=mapSet(m,0,float32(seed));m=mapSet(m,1,1.25);m=mapSet(m,2,-.5);const old=m;const a=mapGet(m,k);m=mapSet(m,k,float32(seed)+.25);return float64(a.value)+float64(mapGet(m,k).value)*2.0+float64(len(old));}
function Unsigned(k:uint64):int64{let m=new Map<uint64,int8>();m=mapSet(m,0,-128);m=mapSet(m,18446744073709551615,127);const r=mapGet(m,k);return int64(r.value)+(r.ok?1000:0);}
function Empty():int64{let m=new Map<int64,int64>();const a=mapGet(m,0);m=mapDelete(m,0);return len(m)+a.value+(a.ok?10:0)+(mapHas(m,0)?20:0);}
function Dependencies():int64{let m=new Map<int64,int64>();m=mapSet(m,7,8);m=mapSet(m,len(m),mapGet(m,7).value+1);m=mapDelete(m,len(m)-1);return mapGet(m,7).value+len(m)*100;}
function result():uint64{return Values(7,0,9);}
`

type mapInput struct {
	seed, n uint32
	key     int64
}

func mapInputs() []mapInput {
	var out []mapInput
	for _, seed := range []uint32{0, 1, 127, 1<<24 + 1, 1 << 31, math.MaxUint32} {
		for _, k := range []int64{math.MinInt64, -7, -2, -1, 0, 1, 2, 14, math.MaxInt64} {
			out = append(out, mapInput{seed, uint32(len(out) % 17), k})
		}
	}
	r := rand.New(rand.NewSource(84203))
	for j := 0; j < 512; j++ {
		out = append(out, mapInput{r.Uint32(), r.Uint32(), int64(r.Intn(40) - 10)})
	}
	return out
}

// Go equivalents explicitly clone tables to model independently owned values,
// rather than Go map assignment's shared mutation semantics.
func mapExpected(c mapInput) string {
	original := map[int64]uint32{-7: c.seed}
	for j := uint32(0); j < c.n%17; j++ {
		original[int64(j)-2] = c.seed + j
	}
	clone := func(a map[int64]uint32) map[int64]uint32 {
		b := make(map[int64]uint32, len(a))
		for k, v := range a {
			b[k] = v
		}
		return b
	}
	before, ok := original[c.key]
	changed := clone(original)
	changed[c.key] = c.seed ^ 165
	removed := clone(changed)
	delete(removed, c.key)
	parameter := clone(original)
	parameter[c.key] = 99
	value := uint64(before) + uint64(changed[c.key])*3 + uint64(original[c.key])*5 + uint64(len(changed))*7 + uint64(len(removed))*11 + uint64(len(original))*13 + (uint64(parameter[c.key])+uint64(len(parameter))*3)*17
	if ok {
		value += 42
	}
	texts := map[string]string{"": "empty012345678901234567890123456789", "a": "plain", "a\x00b": "embedded012345678901234567890123456789", "🐱": "unicode"}
	key := "missing"
	switch c.key % 5 {
	case 0:
		key = ""
	case 1:
		key = "a"
	case 2:
		key = "a\x00b"
	case 3:
		key = "🐱"
	}
	textValue, textOK := texts[key]
	remaining := len(texts)
	if textOK {
		remaining--
	}
	text := int64(len(textValue)*6 + len("replacement012345678901234567890123456789")*3 + remaining*7 + len(texts)*11)
	if textOK {
		text += 32
	}
	flags := int64(44)
	if c.key%2 == 0 {
		flags++
	} else {
		flags += 16
	}
	reals := map[int64]float32{0: float32(c.seed), 1: 1.25, 2: -.5}
	real := float64(reals[c.key]) + float64(float32(float32(c.seed)+.25))*2 + 3
	u := uint64(c.key)
	unsigned := int64(0)
	if u == 0 {
		unsigned = 872
	}
	if u == math.MaxUint64 {
		unsigned = 1127
	}
	dependency := map[int64]int64{7: 8}
	dependency[int64(len(dependency))] = dependency[7] + 1
	delete(dependency, int64(len(dependency))-1)
	return fmt.Sprintf("%d %d %d %d %d 0 %d\n", value, text, flags, math.Float64bits(real), unsigned, dependency[7]+int64(len(dependency))*100)
}

func checkMapProgram(t *testing.T, modes []string) {
	t.Helper()
	data, diag, err := invoke(t, buildFrontend(t), mapSource)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory != kir.MemoryHosted {
		t.Fatal("maps require hosted policy")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	harness := fmt.Sprintf(`
#include <iostream>
int main(){std::uint32_t s,n;std::int64_t k;while(std::cin>>s>>k>>n){std::cout<<%s(s,k,n)<<' '<<%s(k)<<' '<<%s(k)<<' '<<std::bit_cast<std::uint64_t>(%s(s,k))<<' '<<%s(static_cast<std::uint64_t>(k))<<' '<<%s()<<' '<<%s()<<'\n';}}
`, symbols["Values"], symbols["Text"], symbols["Flags"], symbols["Reals"], symbols["Unsigned"], symbols["Empty"], symbols["Dependencies"])
	cpp = append(cpp, []byte(harness)...)
	var input, want strings.Builder
	cases := mapInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, c.seed, c.key, c.n)
		want.WriteString(mapExpected(c))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), modes)
	t.Logf("%d inputs x seven results per executed mode match handwritten Go; configured modes: %s (pass/skip results are listed separately)", len(cases), strings.Join(modes, ", "))
}
func TestCPPFrontendMapsDifferential(t *testing.T) { checkMapProgram(t, []string{"O0", "O2", "gcc"}) }
func TestCPPFrontendMapsNativeMemory(t *testing.T) {
	checkMapProgram(t, []string{"asan", "lsan", "valgrind"})
}
