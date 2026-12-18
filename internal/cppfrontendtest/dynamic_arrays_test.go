package cppfrontendtest

import (
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const dynamicArraySource = `
type Numbers=Array<Word>;
type Word=uint32;
function Make(seed:uint32,n:uint32):Numbers{
 let xs:Numbers=[seed];
 for(let j:uint32=0;j<n%17;j++){xs=append(xs,seed+j);}
 return xs;
}
function Sum(xs:Numbers):uint64{
 let total:uint64=0;
 for(let j:int64=0;j<len(xs);j++){const read=arrayRead(xs,j);total+=uint64(read.value);}
 return total;
}
function ParameterCopy(xs:Numbers):uint64{const f:(v:Numbers)=>uint64=Sum;xs=append(xs,99);return f(xs);}
function Values(seed:uint32,i:int64,n:uint32):uint64{
 let xs=Make(seed,n);const original=xs;const before=Sum(original);
 const read=arrayRead(xs,i);const changed=arrayWrite(xs,i,seed^165);
 xs=changed.value;xs=append(xs,7,seed);
 const wrapped:{xs:Numbers}={xs:xs};const boxed:[1]Numbers=[wrapped.xs];
 const after=Sum(boxed[0]);
 return before+Sum(original)*3+after*5+uint64(read.value)*7+(read.ok?11:0)
 +(changed.ok?13:0)+uint64(len(xs))*17+ParameterCopy(original)*19;
}
function Text(i:int64):int64{
 const original:Array<string> = ["alpha012345678901234567890123456789","🐱","a\0b"];
 let xs=append(original,"omega012345678901234567890123456789");
 const read=arrayRead(xs,i);const changed=arrayWrite(xs,i,"replacement012345678901234567890123456789");
 xs=changed.value;const again=arrayRead(xs,i);const untouched=arrayRead(original,i);
 return len(read.value)+len(again.value)*3+len(untouched.value)*7+len(xs)*11
 +(read.ok?13:0)+(changed.ok?17:0)+(untouched.ok?19:0);
}
function Flags(i:int64):int64{
 const original:Array<boolean> = [true,false,true];const updated=arrayWrite(original,i,false);
 const xs=append(updated.value,false,true);const a=arrayRead(xs,i);const b=arrayRead(original,i);
 return (a.value?1:0)+(b.value?2:0)+(a.ok?4:0)+(b.ok?8:0)+(updated.ok?16:0)+len(xs)*32;
}
function Reals(seed:uint32,i:int64):float64{
 const xs:Array<float32> = [float32(seed),1.25,-.5];const read=arrayRead(xs,i);
 const changed=arrayWrite(xs,i,float32(seed)+.25);
 const ys=append(changed.value,float32(2.5));const again=arrayRead(ys,i);
 return float64(read.value)+float64(again.value)*2.0+float64(len(ys));
}
function Unsigned(i:uint64):int64{const xs:Array<int8> = [-128,127];const r=arrayRead(xs,i);return int64(r.value)+(r.ok?1000:0);}
function Empty():int64{let xs:Array<int64> = [];const a=arrayRead(xs,-1);const b=arrayWrite(xs,0,9);xs=append(xs,1);return len(b.value)+len(xs)+(a.ok?10:0)+(b.ok?20:0)+a.value;}
function Dependencies():int64{let xs:Array<int64> = [7,8];xs=append(xs,arrayRead(xs,0).value);xs=append(xs,len(xs));return arrayRead(xs,2).value+arrayRead(xs,3).value*10+len(xs);}
function result():uint64{return Values(7,0,9);}
`

type dynamicArrayInput struct {
	seed, n uint32
	index   int64
}

func dynamicArrayInputs() []dynamicArrayInput {
	var inputs []dynamicArrayInput
	for _, seed := range []uint32{0, 1, 127, 1<<24 + 1, math.MaxUint32} {
		for _, i := range []int64{math.MinInt64, -1, 0, 1, 2, 3, 4, 16, 17, math.MaxInt64} {
			inputs = append(inputs, dynamicArrayInput{seed, uint32(len(inputs) % 17), i})
		}
	}
	r := rand.New(rand.NewSource(51973))
	for i := 0; i < 512; i++ {
		inputs = append(inputs, dynamicArrayInput{r.Uint32(), r.Uint32(), int64(r.Intn(40) - 10)})
	}
	return inputs
}

// These equivalents deliberately copy storage: Pomeranian Array values do not
// have the implicit shared backing arrays of ordinary Go slices.
func dynamicArrayExpected(c dynamicArrayInput) string {
	xs := []uint32{c.seed}
	for j := uint32(0); j < c.n%17; j++ {
		xs = append(xs, c.seed+j)
	}
	sum := func(a []uint32) uint64 {
		var out uint64
		for _, v := range a {
			out += uint64(v)
		}
		return out
	}
	before := sum(xs)
	ok := c.index >= 0 && uint64(c.index) < uint64(len(xs))
	var read uint32
	updated := append([]uint32(nil), xs...)
	if ok {
		read = xs[c.index]
		updated[c.index] = c.seed ^ 165
	}
	updated = append(updated, 7, c.seed)
	values := before + before*3 + sum(updated)*5 + uint64(read)*7 + uint64(len(updated))*17 + (before+99)*19
	if ok {
		values += 24
	}
	original := []string{"alpha012345678901234567890123456789", "🐱", "a\x00b"}
	texts := append(append([]string(nil), original...), "omega012345678901234567890123456789")
	var text int64 = 44
	if c.index >= 0 && c.index < int64(len(texts)) {
		text += int64(len(texts[c.index])+len("replacement012345678901234567890123456789")*3) + 30
	}
	if c.index >= 0 && c.index < int64(len(original)) {
		text += int64(len(original[c.index])*7) + 19
	}
	flags := int64(160)
	if c.index >= 0 && c.index < 5 {
		flags += 4
		if c.index == 4 {
			flags++
		}
	}
	if c.index >= 0 && c.index < 3 {
		flags += 24
		if c.index != 1 {
			flags += 2
		}
	}
	reals := []float32{float32(c.seed), 1.25, -.5}
	var a, b float32
	if c.index >= 0 && c.index < 3 {
		a = reals[c.index]
		b = float32(float32(c.seed) + .25)
	}
	if c.index == 3 {
		b = 2.5
	}
	real := float64(a) + float64(b)*2 + 4
	u := uint64(c.index)
	unsigned := int64(0)
	if u < 2 {
		unsigned = 1000
		if u == 0 {
			unsigned -= 128
		} else {
			unsigned += 127
		}
	}
	dependency := []int64{7, 8}
	dependency = append(dependency, dependency[0])
	dependency = append(dependency, int64(len(dependency)))
	return fmt.Sprintf("%d %d %d %d %d 1 %d\n", values, text, flags, math.Float64bits(real), unsigned, dependency[2]+dependency[3]*10+int64(len(dependency)))
}

func dynamicArrayHarness(m kir.Module) string {
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	return fmt.Sprintf(`
#include <iostream>
int main(){std::uint32_t s,n;std::int64_t i;while(std::cin>>s>>i>>n){
std::cout<<%s(s,i,n)<<' '<<%s(i)<<' '<<%s(i)<<' '
<<std::bit_cast<std::uint64_t>(%s(s,i))<<' '<<%s(static_cast<std::uint64_t>(i))<<' '<<%s()<<' '<<%s()<<'\n';}}
`, symbols["Values"], symbols["Text"], symbols["Flags"], symbols["Reals"], symbols["Unsigned"], symbols["Empty"], symbols["Dependencies"])
}

func checkDynamicArrayProgram(t *testing.T, modes []string) {
	t.Helper()
	data, diag, err := invoke(t, buildFrontend(t), dynamicArraySource)
	if err != nil || diag != "" {
		t.Fatalf("frontend: %v %s", err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Memory != kir.MemoryHosted {
		t.Fatal("dynamic storage must opt into hosted memory")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	cpp = append(cpp, []byte(dynamicArrayHarness(m))...)
	checkNativeOwnerProgram(t, cpp)
	dir := t.TempDir()
	path := filepath.Join(dir, "dynamic.cpp")
	if err := os.WriteFile(path, cpp, 0600); err != nil {
		t.Fatal(err)
	}
	var input, want strings.Builder
	cases := dynamicArrayInputs()
	for _, c := range cases {
		fmt.Fprintln(&input, c.seed, c.index, c.n)
		want.WriteString(dynamicArrayExpected(c))
	}
	activeModes := 0
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			if mode == "lsan" {
				requireLSanRuntime(t)
			}
			compiler := "clang++"
			if mode == "gcc" {
				compiler = "g++"
			}
			flags := []string{"-std=c++20", "-Wall", "-Wextra", "-Werror", "-O2", "-gdwarf-4", "-fno-pie", "-no-pie"}
			switch mode {
			case "O0":
				flags = append(flags, "-O0", "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "O2", "gcc":
				flags = append(flags, "-fsanitize=undefined", "-fno-sanitize-recover=all")
			case "asan":
				flags = append(flags, "-fsanitize=address,undefined", "-fno-sanitize-recover=all")
			case "lsan":
				flags = append(flags, "-fsanitize=leak")
			case "valgrind":
			default:
				t.Fatal("unknown mode")
			}
			binary := filepath.Join(dir, "dynamic-"+mode)
			ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
			out, err := exec.CommandContext(ctx, compiler, append(flags, path, "-o", binary)...).CombinedOutput()
			cancel()
			if err != nil {
				t.Fatalf("compile: %v %s", err, out)
			}
			ctx, cancel = context.WithTimeout(context.Background(), time.Minute)
			defer cancel()
			cmd := exec.CommandContext(ctx, binary)
			if mode == "valgrind" {
				cmd = exec.CommandContext(ctx, "valgrind", "--quiet", "--error-exitcode=99", "--leak-check=full", "--show-leak-kinds=all", "--errors-for-leak-kinds=all", binary)
			}
			cmd.Env = append(os.Environ(), "ASAN_OPTIONS=detect_leaks=0:halt_on_error=1", "UBSAN_OPTIONS=halt_on_error=1", "LSAN_OPTIONS=exitcode=23")
			cmd.Stdin = strings.NewReader(input.String())
			out, err = cmd.CombinedOutput()
			if err != nil || string(out) != want.String() {
				got, expected := strings.Split(string(out), "\n"), strings.Split(want.String(), "\n")
				for i := range cases {
					if i >= len(got) {
						break
					}
					if got[i] != expected[i] {
						t.Fatalf("case %d %+v: %v\ngot %s\nwant %s", i, cases[i], err, got[i], expected[i])
					}
				}
				t.Fatalf("runtime: %v %s", err, out)
			}
			activeModes++
		})
	}
	t.Logf("%d inputs x seven results x %d active modes = %d results match independent handwritten Go value-copy equivalents", len(cases), activeModes, len(cases)*7*activeModes)
}

func TestCPPFrontendDynamicArraysDifferential(t *testing.T) {
	checkDynamicArrayProgram(t, []string{"O0", "O2", "gcc"})
}
func TestCPPFrontendDynamicArraysNativeMemory(t *testing.T) {
	checkDynamicArrayProgram(t, []string{"asan", "lsan", "valgrind"})
}
