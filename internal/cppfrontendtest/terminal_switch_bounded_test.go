package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const terminalSwitchBoundedSource = `function Pick(a:BoundedBox<int64>,b:BoundedBox<int64>,flag:boolean):BoundedBox<int64>{switch(flag){case true:return a;default:return b;}}
function EvaluateBounded(seed:int64):[6]int64{
 const n=seed%1000;const flag=seed%2==0;let value=0;let present=0;let again=0;let reused=0;
 {const a=tryBox(n);const b=tryBox(n+10);const chosen=Pick(a,b,flag);const got=boxReadChecked(chosen);value=got.value;present=got.ok?1:0;
  const next=tryBox(n+20);const found=boxReadChecked(next);again=found.value;reused=found.ok?1:0;}
 const last=boxReadChecked(tryBox(42));return [value,present,again,reused,last.value,last.ok?1:0];
}function result():int64{return 0;}`

func testTerminalSwitchBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": terminalSwitchBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded terminal dispatch")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				var a, b *int64
				if capacity > 0 {
					v := n
					a = &v
				}
				if capacity > 1 {
					v := n + 10
					b = &v
				}
				chosen := b
				if seed%2 == 0 {
					chosen = a
				}
				var value, present, again, reused, last, ok int64
				used := uint32(0)
				if chosen != nil {
					value = *chosen
					present = 1
					used = 1
				}
				if capacity > used {
					again = n + 20
					reused = 1
				}
				if capacity > 0 {
					last = 42
					ok = 1
				}
				fmt.Fprintln(&want, value, present, again, reused, last, ok, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: returned selected slot, automatic unselected-parameter release, immediate reuse and zero occupied slots after return", len(rows), capacity)
		})
	}
}
