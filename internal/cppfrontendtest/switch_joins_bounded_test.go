package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const switchJoinBoundedSource = `
function EvaluateBounded(seed:int64):[6]int64{
 const n=seed%1000;let value=0;let present=0;let again=0;let reused=0;
 {let p=tryBox(n);switch(seed%2){case 0:{const old=p;p=tryBox(n+10);}break;default:{p=tryBox(n+20);}break;}
  const got=boxReadChecked(p);value=got.value;present=got.ok?1:0;
  const next=boxReadChecked(tryBox(n+30));again=next.value;reused=next.ok?1:0;}
 const last=boxReadChecked(tryBox(42));return [value,present,again,reused,last.value,last.ok?1:0];
}function result():int64{return 0;}`

func testSwitchJoinBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": switchJoinBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded join")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			for _, seed := range lazyOwnerInputs() {
				fmt.Fprintln(&input, seed)
				var value, present, again, reused, last, ok int64
				// The RHS allocation precedes assignment cleanup. Moving the old slot into
				// a case local keeps it occupied until that case exits.
				if capacity > 1 {
					value = seed%1000 + 20
					if seed%2 == 0 {
						value = seed%1000 + 10
					}
					present = 1
				}
				if capacity > uint32(present) {
					again = seed%1000 + 30
					reused = 1
				}
				if capacity > 0 {
					last = 42
					ok = 1
				}
				fmt.Fprintln(&want, value, present, again, reused, last, ok, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: case-local transfer, RHS allocation before reassignment cleanup, absence, reuse and zero occupied slots after return", len(lazyOwnerInputs()), capacity)
		})
	}
}
