package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const mutableOwnerFieldBoundedSource = `import {Fresh} from "./resources.kirsrc";
function EvaluateBounded(seed:int64):[4]int64{
 const n=seed%1000;const flag=n%2==0;let r=Fresh(n);
 boxWrite(r.owner,boxRead(r.owner)+boxReadChecked(tryBox(n+1)).value);
 boxWrite(r.second,(flag?boxRead(r.owner):r.tag)+boxReadChecked(tryBox(n+2)).value);
 const after=boxReadChecked(tryBox(42));return [boxRead(r.owner),boxRead(r.second),after.value,after.ok?1:0];
}function result():int64{return 0;}`

func testMutableOwnerFieldBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": mutableOwnerFieldBoundedSource, "resources.kirsrc": ownerProjectionHelpers}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				owner := n
				extra, last, ok := int64(0), int64(0), int64(0)
				if capacity > 0 {
					owner += n + 1
					extra = n + 2
					last, ok = 42, 1
				}
				second := n + 2
				if n%2 == 0 {
					second = owner
				}
				second += extra
				fmt.Fprintln(&want, owner, second, last, ok, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: ordered read/checked-value/mutation and zero occupied slots after return", len(rows), capacity)
		})
	}
}
