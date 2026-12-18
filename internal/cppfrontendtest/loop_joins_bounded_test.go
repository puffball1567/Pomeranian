package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const loopJoinBoundedSource = `
function EvaluateBounded(seed:int64):[8]int64{
 const n=seed%1000;let sum=0;let flags=0;let value=0;let present=0;let nextValue=0;let nextOK=0;
 {let p=tryBox(n);for(let i=0;i<3;i++){const old=p;p=tryBox(n+i+10);const got=boxReadChecked(p);sum+=got.value;flags=flags*10+(got.ok?1:0);if(i%2==0){continue;}}
 const got=boxReadChecked(p);value=got.value;present=got.ok?1:0;const next=boxReadChecked(tryBox(n+30));nextValue=next.value;nextOK=next.ok?1:0;}
 const last=boxReadChecked(tryBox(42));return [sum,flags,value,present,nextValue,nextOK,last.value,last.ok?1:0];
}function result():int64{return 0;}`

func testLoopJoinBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": loopJoinBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			symbol := ""
			for _, f := range m.Functions {
				if f.Name == "EvaluateBounded" {
					symbol = f.Symbol
				}
			}
			if symbol == "" {
				t.Fatal("missing bounded loop")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			for _, seed := range lazyOwnerInputs() {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				sum, flags, value, present, next, nextOK, last, ok := int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0), int64(0)
				// Model logical occupancy independently of C++ destructor implementation.
				occupied := capacity > 0
				for i := int64(0); i < 3; i++ {
					used := uint32(0)
					if occupied {
						used = 1
					}
					fresh := capacity > used
					occupied = fresh
					flags *= 10
					if fresh {
						value = n + i + 10
						sum += value
						flags++
					} else {
						value = 0
					}
				}
				if occupied {
					present = 1
				}
				if capacity > uint32(present) {
					next = n + 30
					nextOK = 1
				}
				if capacity > 0 {
					last = 42
					ok = 1
				}
				fmt.Fprintln(&want, sum, flags, value, present, next, nextOK, last, ok, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: repeated transfer/reassignment, continue cleanup, absent/live alternation, later reuse and zero occupied slots", len(lazyOwnerInputs()), capacity)
		})
	}
}
