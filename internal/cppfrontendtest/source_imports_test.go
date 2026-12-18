package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSourceModules(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, source := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
func sourceImportFiles() map[string]string {
	return map[string]string{
		"main.kirsrc": `import { Left as L } from "./parts/left.kirsrc"
import { Right as R } from "./parts/right.kirsrc";
import {Transform, Twice as Double, Make, BuildMap, Real as NativeReal, Join, Callback} from "./core.kirsrc";
function Hidden(x:uint32):uint32{return x+307;}
function WithParameter(Transform:(x:uint32)=>uint32,x:uint32):uint32{return Transform(x);}
function Shadow(seed:uint32):uint32{const saved=seed;const Transform=(x:uint32):uint32=>x+23;const captured=(x:uint32=saved):uint32=>Transform(x);return captured();}
function Values(seed:uint32,key:int64,n:uint32):uint64{
 let xs=Make(seed);const original=xs;
 for(let j:uint32=0;j<n%17;j++){xs=append(xs,seed+j);}
 const read=arrayRead(xs,key);const changed=arrayWrite(xs,key,seed^165);
 const m=BuildMap(seed);const lookup=mapGet(m,key%2==0?"a\0b":"missing");const updated=mapSet(m,"a\0b",seed+9);
 const fn:(x:uint32)=>uint32=Double;const record={Double:Double};const callback=Callback();
 return L(seed)+R(seed)*3+uint64(Transform(seed))*5+uint64(fn(seed))*7+uint64(record.Double(seed))*11
 +uint64(WithParameter(callback,seed))*13+uint64(Shadow(seed))*17+uint64(Hidden(seed))*19
 +uint64(len(xs))*23+uint64(len(original))*29+uint64(read.value)*31+uint64(arrayRead(changed.value,key).value)*37
 +uint64(lookup.value)*41+uint64(mapGet(updated,"a\0b").value)*43+uint64(mapGet(m,"a\0b").value)*47
 +(read.ok?53:0)+(lookup.ok?59:0);
}
function Reals(seed:uint32):float64{return float64(NativeReal(seed))+.5;}
function Text(seed:uint32):int64{return len(Join(formatInteger(seed)))+len(Join(""));}
function result():uint64{return Values(7,0,9);}`,
		"parts/left.kirsrc":  `import {Transform} from "../core.kirsrc";function Hidden(x:uint32):uint32{return x+101;}export function Left(x:uint32):uint64{return uint64(Transform(x))+uint64(Hidden(x))*3;}`,
		"parts/right.kirsrc": `import {Transform as Apply} from ".././core.kirsrc";function Hidden(x:uint32):uint32{return x+211;}export function Right(x:uint32):uint64{return uint64(Apply(x,3))+uint64(Hidden(x))*5;}`,
		"core.kirsrc": `import {Offset} from "./shared/leaf.kirsrc";
type Word=uint32;type Numbers=Array<Word>;type Counters=Map<string,Word>;
const Bias:Word=17;const Prefix:string="long012345678901234567890123456789";
function Hidden(x:Word):Word{return x*3+Offset();}
export function Transform(x:Word,add:Word=Bias):Word{return Hidden(x)+add;}
export const Twice=(x:Word):Word=>x*2;
export function Make(seed:Word):Numbers{return [seed,seed+1];}
export function BuildMap(seed:Word):Counters{let m=new Map<string,Word>();m=mapSet(m,"a\0b",seed);return m;}
export function Real(x:Word):float32{return float32(x)*.25+1.25;}
export function Join(x:string):string{return Prefix+x+"\0z";}
export function Callback():(x:Word)=>Word{return Hidden;}`,
		"shared/leaf.kirsrc": `export function Offset():uint32{return 5;}function result(x:uint32):uint32{return x+99;}`,
	}
}

func sourceImportInputs() []mapInput {
	var out []mapInput
	for _, seed := range []uint32{0, 1, 1<<24 + 1, math.MaxUint32} {
		for _, k := range []int64{math.MinInt64, -1, 0, 1, 2, 18, math.MaxInt64} {
			out = append(out, mapInput{seed, uint32(len(out) % 17), k})
		}
	}
	r := rand.New(rand.NewSource(79803))
	for i := 0; i < 512; i++ {
		out = append(out, mapInput{r.Uint32(), r.Uint32(), int64(r.Intn(40) - 10)})
	}
	return out
}
func sourceImportExpected(c mapInput) string {
	hidden := func(x uint32) uint32 { return x*3 + 5 }
	left := uint64(hidden(c.seed)+17) + uint64(c.seed+101)*3
	right := uint64(hidden(c.seed)+3) + uint64(c.seed+211)*5
	original := []uint32{c.seed, c.seed + 1}
	xs := append([]uint32(nil), original...)
	for j := uint32(0); j < c.n%17; j++ {
		xs = append(xs, c.seed+j)
	}
	var read, changed uint32
	ok := c.key >= 0 && uint64(c.key) < uint64(len(xs))
	if ok {
		read = xs[c.key]
		changed = c.seed ^ 165
	}
	table := map[string]uint32{"a\x00b": c.seed}
	key := "missing"
	if c.key%2 == 0 {
		key = "a\x00b"
	}
	lookup, present := table[key]
	updated := make(map[string]uint32, len(table))
	for k, v := range table {
		updated[k] = v
	}
	updated["a\x00b"] = c.seed + 9
	value := left + right*3 + uint64(hidden(c.seed)+17)*5 + uint64(c.seed*2)*18 + uint64(hidden(c.seed))*13 + uint64(c.seed+23)*17 + uint64(c.seed+307)*19
	value += uint64(len(xs))*23 + uint64(len(original))*29 + uint64(read)*31 + uint64(changed)*37 + uint64(lookup)*41 + uint64(updated["a\x00b"])*43 + uint64(table["a\x00b"])*47
	if ok {
		value += 53
	}
	if present {
		value += 59
	}
	real := float32(float32(c.seed) * .25)
	real = float32(real + 1.25)
	text := len("long012345678901234567890123456789"+fmt.Sprint(c.seed)+"\x00z") + len("long012345678901234567890123456789"+"\x00z")
	return fmt.Sprintf("%d %d %d %d %d\n", value, math.Float64bits(float64(real)+.5), text, c.seed+23, hidden(c.seed))
}
func checkSourceImportProgram(t *testing.T, modes []string) {
	t.Helper()
	dir := writeSourceModules(t, sourceImportFiles())
	frontend := buildFrontend(t)
	data, err := sourcecompiler.Generate(context.Background(), sourcecompiler.Options{Frontend: frontend, SourceFile: filepath.Join(dir, "main.kirsrc"), Emit: "kir"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory != kir.MemoryHosted {
		t.Fatal("module graph lost hosted memory")
	}
	count := 0
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
		if strings.HasSuffix(f.Name, "_Transform") {
			count++
		}
	}
	if count != 1 {
		t.Fatal("diamond duplicated canonical core module", count)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	harness := fmt.Sprintf(`
#include <iostream>
int main(){std::uint32_t s,n;std::int64_t k;while(std::cin>>s>>k>>n){std::cout<<%s(s,k,n)<<' '<<std::bit_cast<std::uint64_t>(%s(s))<<' '<<%s(s)<<' '<<%s(s)<<' '<<%s(%s(),s)<<'\n';}}
`, symbols["Values"], symbols["Reals"], symbols["Text"], symbols["Shadow"], symbols["WithParameter"], symbols["$module_2_Callback"])
	// IDs follow canonical first discovery, not directory enumeration. Find the
	// exported callback by its source suffix rather than depending on an ID.
	for _, f := range m.Functions {
		if strings.HasSuffix(f.Name, "_Callback") {
			harness = fmt.Sprintf(`
#include <iostream>
int main(){std::uint32_t s,n;std::int64_t k;while(std::cin>>s>>k>>n){std::cout<<%s(s,k,n)<<' '<<std::bit_cast<std::uint64_t>(%s(s))<<' '<<%s(s)<<' '<<%s(s)<<' '<<%s(%s(),s)<<'\n';}}
`, symbols["Values"], symbols["Reals"], symbols["Text"], symbols["Shadow"], symbols["WithParameter"], f.Symbol)
		}
	}
	var input, want strings.Builder
	cases := sourceImportInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, c.seed, c.key, c.n)
		want.WriteString(sourceImportExpected(c))
	}
	checkMapNativeModes(t, append(cpp, []byte(harness)...), input.String(), want.String(), modes)
	t.Logf("%d inputs x five results x %d modes = %d comparisons against handwritten Go; five-file diamond and module-local names", len(cases), len(modes), len(cases)*5*len(modes))
}
func TestCPPFrontendSourceImportsDifferential(t *testing.T) {
	checkSourceImportProgram(t, []string{"O0", "O2", "gcc"})
}
func TestCPPFrontendSourceImportsNativeMemory(t *testing.T) {
	checkSourceImportProgram(t, []string{"asan", "lsan", "valgrind"})
}
