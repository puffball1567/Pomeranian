package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownedSpreadBoundedSource = `
import {Fresh} from "./resources.kirsrc";
function EvaluateBounded(seed:int64):[5]int64{
 const n=seed%1000;const r=Fresh(n);
 const merged={probe:boxReadChecked(tryBox(n+10)).value,...r,tag:boxReadChecked(tryBox(n+20)).value};
 const retired={...merged,owner:n+30,second:boxReadChecked(tryBox(n+40)).value,gate:boxHas(tryBox(n+50))};
 const last=boxReadChecked(tryBox(42));
 return [retired.probe,retired.tag,retired.second,retired.gate?1:0,last.value];
}
function result():int64{return 0;}`

func testOwnedSpreadBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"resources.kirsrc": ownerProjectionHelpers, "main.kirsrc": ownedSpreadBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded spread evaluator")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				values := [5]int64{}
				if capacity > 0 {
					n := seed % 1000
					values = [5]int64{n + 10, n + 20, n + 40, 1, 42}
				}
				for _, v := range values {
					fmt.Fprint(&want, v, " ")
				}
				fmt.Fprintln(&want, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs, capacity %d: ordered checked observations and no occupied slots after return", len(rows), capacity)
		})
	}
}
