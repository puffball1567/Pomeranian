package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const genericOwnerBoundedSource = `import cpp {Reset,Step,Count} from "argument_trace";import {Read,Update,Fresh} from "./generic.kirsrc";
function BRead<T>(p:BoundedBox<int64>,value:T):T{boxReadChecked(p);return value;}
function BDrop<T>(p:BoundedBox<int64>,value:T):T{const q=p;boxReadChecked(q);return value;}
function EvaluateGenericBounded(seed:int64):[8]int64{
 Reset();const n=seed%1000;let p=tryBox(n);
 const first=BRead<int64>(p,boxReadChecked(tryBox(n+1)).value);const dropped=BDrop<int64>(p,Step(1,3));const reused=boxReadChecked(tryBox(42));
 let owner=box(n);const x=Read<int64>(owner,boxReadChecked(tryBox(n+2)).value);let r=Fresh(n+10);
 const y=Update<int64>(r.owner,boxReadChecked(tryBox(4)).value,Step(2,5));
 return [first,dropped,reused.value,reused.ok?1:0,x,y,boxRead(r.owner),Count()];
}function result():int64{return 0;}`

func testGenericOwnerBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": genericOwnerBoundedSource, "generic.kirsrc": genericOwnerHelpers}, "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity})
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			symbol := ""
			for _, f := range m.Functions {
				if f.Name == "EvaluateGenericBounded" {
					symbol = f.Symbol
				}
			}
			if symbol == "" {
				t.Fatal("missing generic bounded evaluator")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			for _, seed := range lazyOwnerInputs() {
				n := seed % 1000
				first, reused, ok, x, owner := int64(0), int64(0), int64(0), int64(0), n+10
				if capacity > 0 {
					reused = 42
					ok = 1
					x = n + 2
					owner += 4
				}
				if capacity > 1 {
					first = n + 1
				}
				fmt.Fprintln(&input, seed)
				fmt.Fprintln(&want, first, 3, reused, ok, x, 5, owner, 2, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: concrete generic bounded borrows/consumption, slot reuse, Box/field calls with temporary snapshots and zero live slots", len(lazyOwnerInputs()), capacity)
		})
	}
}
