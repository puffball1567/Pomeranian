package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownerArgumentBoundedSource = `import cpp {Reset,Step,Count} from "argument_trace";
function Peek(p:BoundedBox<int64>,n:int64):int64{return boxReadChecked(p).value+n;}
function Drop(p:BoundedBox<int64>,n:int64):int64{const q=p;return boxReadChecked(q).value+n;}
function EvaluateBounded(seed:int64):[7]int64{
 Reset();const n=seed%1000;let observed=0;let consumed=0;let reused=0;let ok=0;
 {let p=tryBox(n);const q=tryBox(n+10);observed=Peek(p,Step(1,boxReadChecked(q).value));consumed=Drop(p,Step(2,3));const next=boxReadChecked(tryBox(n+20));reused=next.value;ok=next.ok?1:0;}
 const last=boxReadChecked(tryBox(42));return [observed,consumed,reused,ok,last.value,last.ok?1:0,Count()];
}function result():int64{return 0;}`

func testOwnerArgumentBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": ownerArgumentBoundedSource}, "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity})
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
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			for _, seed := range lazyOwnerInputs() {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				observed, consumed, reused, ok, last, lastOK := int64(0), int64(3), int64(0), int64(0), int64(0), int64(0)
				if capacity > 0 {
					observed = n
					consumed = n + 3
					reused = n + 20
					ok = 1
					last = 42
					lastOK = 1
				}
				if capacity > 1 {
					observed += n + 10
				}
				fmt.Fprintln(&want, observed, consumed, reused, ok, last, lastOK, 2, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d inputs at capacity %d: reference staging, checked snapshots, consuming release before later allocation and zero occupied slots", len(lazyOwnerInputs()), capacity)
		})
	}
}
