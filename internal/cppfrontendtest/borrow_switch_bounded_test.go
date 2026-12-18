package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const borrowSwitchBoundedSource = `function EvaluateBounded(seed:int64):[5]int64{
 const n=seed%1000;let sum=0;let first=0;let second=0;
 for(let i=0;i<3;i++){
  switch(i%2){
   case 0:{const a=tryBox(n+i);const c=tryBox(n+i+1);const ar=boxReadChecked(a);const cr=boxReadChecked(c);sum+=ar.value+cr.value;first+=ar.ok?1:0;second+=cr.ok?1:0;const moved=a;sum+=boxReadChecked(moved).value;if(i==2){continue;}}
   default:{const b=tryBox(n+i+10);const d=tryBox(n+i+11);const br=boxReadChecked(b);const dr=boxReadChecked(d);sum+=br.value+dr.value;first+=br.ok?1:0;second+=dr.ok?1:0;if(i==1){break;}}
  }
  sum+=boxReadChecked(tryBox(42)).value;
 }
 const last=boxReadChecked(tryBox(42));return [sum,first,second,last.value,last.ok?1:0];
}function result():int64{return 0;}`

func testBorrowSwitchBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": borrowSwitchBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded switch")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				var sum, first, second, last, ok int64
				observe := func(a, b int64, move bool) {
					if capacity > 0 {
						sum += a
						first++
						if move {
							sum += a
						}
					}
					if capacity > 1 {
						sum += b
						second++
					}
				}
				for i := int64(0); i < 3; i++ {
					switch i % 2 {
					case 0:
						observe(n+i, n+i+1, true)
						if i == 2 {
							continue
						}
						fallthrough
					default:
						observe(n+i+10, n+i+11, false)
						if i == 1 {
							break
						}
					}
					if capacity > 0 {
						sum += 42
					}
				}
				if capacity > 0 {
					last = 42
					ok = 1
				}
				fmt.Fprintln(&want, sum, first, second, last, ok, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: case-local moves, fallthrough slot reuse, switch break and loop continue cleanup; zero occupied slots after return", len(rows), capacity)
		})
	}
}
