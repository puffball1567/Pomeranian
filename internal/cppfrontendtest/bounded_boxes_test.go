package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

const boundedBoxSource = `
type Owner=BoundedBox<int64>;
function score(p:Owner):int64{const r=boxReadChecked(p);return r.value+(r.ok?1000:0);}
function set(p:Owner,n:int64):boolean{return boxWriteChecked(p,n);}
function forward(p:Owner,n:int64):boolean{return set(p,n);}
function take(p:Owner):Owner{return p;}
function early(n:int64):int64{const p=tryBox(n);if(n<0){return score(p);}return score(p)+1;}
function Evaluate(seed:int64):int64{
 let a=tryBox(seed);let b=tryBox(seed+1);boxWriteChecked(b,boxReadChecked(b).value+2);const first=score(a)+score(b);const has=boxHas(a);
 const changed=forward(a,seed+2);const moved=a;a=tryBox(seed+3);
 let scoped=0;{const q=tryBox(seed+4);scoped=score(q);}
 const again=early(seed);b=take(moved);const after=score(a)+score(b);
 a=tryBox(seed+5);const last=score(a);tryBox(seed+6);
 return first+scoped+again+after+last+(has?11:0)+(changed?17:0);
}
function result():int64{return Evaluate(7);}`

// The oracle models logical slots, not Go garbage-collector timing. Every
// release below corresponds to an automatic source scope/owner transition.
func handwrittenBoundedBox(seed int64, capacity int) int64 {
	used := make([]bool, capacity)
	values := make([]int64, capacity)
	create := func(n int64) int {
		for i := range used {
			if !used[i] {
				used[i] = true
				values[i] = n
				return i
			}
		}
		return -1
	}
	release := func(i int) {
		if i >= 0 {
			used[i] = false
		}
	}
	score := func(i int) int64 {
		if i < 0 {
			return 0
		}
		return values[i] + 1000
	}
	a, b := create(seed), create(seed+1)
	if b >= 0 {
		values[b] += 2
	}
	first := score(a) + score(b)
	has := a >= 0
	changed := a >= 0
	if changed {
		values[a] = seed + 2
	}
	moved := a
	a = create(seed + 3)
	q := create(seed + 4)
	scoped := score(q)
	release(q)
	q = create(seed)
	again := score(q)
	if seed >= 0 {
		again++
	}
	release(q)
	release(b)
	b = moved
	after := score(a) + score(b)
	next := create(seed + 5)
	release(a)
	a = next
	last := score(a)
	release(create(seed + 6))
	release(b)
	release(a)
	for _, live := range used {
		if live {
			panic("oracle leaked a logical slot")
		}
	}
	result := first + scoped + again + after + last
	if has {
		result += 11
	}
	if changed {
		result += 17
	}
	return result
}

func boundedSourceModule(t *testing.T, source string, capacity uint32) kir.Module {
	t.Helper()
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", BoxSlots: &capacity})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if m.BoxSlots == nil || *m.BoxSlots != capacity {
		t.Fatal("build capacity did not reach KIR")
	}
	return m
}

func TestCPPFrontendBoundedBoxesDifferential(t *testing.T) {
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(83192))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	for _, capacity := range []uint32{0, 1, 2, 3, 8} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := boundedSourceModule(t, boundedBoxSource, capacity)
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			evaluate := ""
			for _, f := range m.Functions {
				if f.Name == "Evaluate" {
					evaluate = f.Symbol
				}
			}
			if evaluate == "" {
				t.Fatal("missing Evaluate")
			}
			cpp = append(cpp, []byte(fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){auto result=%s(seed);std::size_t live=0;for(auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<result<<' '<<live<<'\n';}}
`, evaluate))...)
			checkNativeOwnerProgram(t, cpp)
			var input, want strings.Builder
			for _, seed := range seeds {
				fmt.Fprintln(&input, seed)
				fmt.Fprintf(&want, "%d 0\n", handwrittenBoundedBox(seed, int(capacity)))
			}
			checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}

func TestCPPFrontendBoundedBoxesPayloadWidths(t *testing.T) {
	source := `function result():int64{
 let a:BoundedBox<int8> = tryBox(-128);let b:BoundedBox<uint8> = tryBox(255);
 let c:BoundedBox<int16> = tryBox(-32768);let d:BoundedBox<uint16> = tryBox(65535);
 let e:BoundedBox<int32> = tryBox(-2147483648);let f:BoundedBox<uint32> = tryBox(4294967295);
 let g:BoundedBox<int64> = tryBox(-9223372036854775808);let h:BoundedBox<uint64> = tryBox(18446744073709551615);
 let i:BoundedBox<boolean> = tryBox(false);boxWriteChecked(i,true);
 const ra=boxReadChecked(a);const rb=boxReadChecked(b);const rc=boxReadChecked(c);const rd=boxReadChecked(d);
 const re=boxReadChecked(e);const rf=boxReadChecked(f);const rg=boxReadChecked(g);const rh=boxReadChecked(h);const ri=boxReadChecked(i);
 return int64(ra.value)+int64(rb.value)+int64(rc.value)+int64(rd.value)+int64(re.value)+int64(rf.value)+rg.value+int64(rh.value)+(ri.value?17:0);
}`
	values := []int64{-128, 255, -32768, 65535, -2147483648, 4294967295, -9223372036854775808, -1, 17}
	for _, capacity := range []uint32{0, 1, 4, 9} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := boundedSourceModule(t, source, capacity)
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){for(int n=0;n<128;++n)std::cout<<%s()<<'\\n';}\n", m.Entry))...)
			var wantValue int64
			for _, n := range values[:int(capacity)] {
				wantValue += n
			}
			checkNativeOwnerProgram(t, cpp)
			checkMapNativeModes(t, cpp, "", strings.Repeat(fmt.Sprintf("%d\n", wantValue), 128), []string{"O0", "O2", "gcc", "asan", "valgrind"})
		})
	}
}
