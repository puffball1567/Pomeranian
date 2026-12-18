package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const borrowLoopBoundedSource = `function EvaluateBounded(seed:int64):[5]int64{
 const n=seed%1000;let sum=0;let first=0;let second=0;
 for(let i=0;i<4;i++){
  const a=tryBox(n+i);const b=tryBox(n+i+10);
  const ar=boxReadChecked(a);const br=boxReadChecked(b);
  sum+=ar.value+br.value;first+=ar.ok?1:0;second+=br.ok?1:0;
  if(i==1){continue;}const moved=a;sum+=boxReadChecked(moved).value;
 }
 const last=boxReadChecked(tryBox(42));return [sum,first,second,last.value,last.ok?1:0];
}function result():int64{return 0;}`

func testBorrowLoopBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": borrowLoopBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				var sum, first, second, last, ok int64
				for i := int64(0); i < 4; i++ {
					var a, b int64
					if capacity > 0 {
						a = n + i
						first++
					}
					if capacity > 1 {
						b = n + i + 10
						second++
					}
					sum += a + b
					if i == 1 {
						continue
					}
					sum += a
				}
				if capacity > 0 {
					last = 42
					ok = 1
				}
				fmt.Fprintln(&want, sum, first, second, last, ok, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: iteration-local moves, continue cleanup and slot reuse; zero occupied slots after return", len(rows), capacity)
		})
	}
}
