package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const fieldReplacementBoundedSource = `import {Fresh} from "./resources.kirsrc";
function EvaluateBounded(seed:int64):[5]int64{
 const n=seed%1000;let r=Fresh(n);
 r.owner=box(n+boxReadChecked(tryBox(n+1)).value);
 r.second=box(boxRead(r.owner)+boxReadChecked(tryBox(n+2)).value);
 r.gate=box(boxHas(tryBox(n)));const last=boxReadChecked(tryBox(42));
 return [boxRead(r.owner),boxRead(r.second),boxRead(r.gate)?1:0,last.value,last.ok?1:0];
}function result():int64{return 0;}`

func testFieldReplacementBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": fieldReplacementBoundedSource, "resources.kirsrc": ownerProjectionHelpers}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded evaluator")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				values := [5]int64{n, n, 0, 0, 0}
				if capacity > 0 {
					values = [5]int64{2*n + 1, 3*n + 3, 1, 42, 1}
				}
				for _, v := range values {
					fmt.Fprint(&want, v, " ")
				}
				fmt.Fprintln(&want, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: checked RHS observations, replacement cleanup and zero occupied slots", len(rows), capacity)
		})
	}
}
