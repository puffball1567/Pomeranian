package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const ownerSelectionBoundedSource = `
function Pick(flag:boolean,a:BoundedBox<int64>,b:BoundedBox<int64>):BoundedBox<int64>{return flag?a:b;}
function Evaluate(seed:int64):[8]int64{
 const n=seed%1000;const flag=n%2==0;let first=0;let present=false;let extra=false;
 {
  const a=tryBox(n);const b=tryBox(n+1);const chosen=flag?a:b;
  const found=boxReadChecked(chosen);first=found.value;present=found.ok;
  const spare=tryBox(n+2);extra=boxHas(spare);
 }
 let second=0;let secondOK=false;
 {
  const fresh=flag?tryBox(n+3):tryBox(n+4);
  const read=boxReadChecked(fresh);second=read.value;secondOK=read.ok;
 }
 let third=0;
 {
  const a=tryBox(n+5);const b=tryBox(n+6);const passed=Pick(flag,a,b);third=boxReadChecked(passed).value;
 }
 const final=tryBox(42);
 return [first,present?1:0,extra?1:0,second,secondOK?1:0,third,boxReadChecked(final).value,boxHas(final)?1:0];
}
function result():int64{return 0;}`

func testOwnerSelectionBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": ownerSelectionBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			symbol := ""
			for _, f := range m.Functions {
				if f.Name == "Evaluate" {
					symbol = f.Symbol
				}
			}
			if symbol == "" {
				t.Fatal("missing bounded selector")
			}
			h := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\\n';}}", symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				flag := n%2 == 0
				values := []int64{0, 0, 0, 0, 0, 0, 0, 0}
				if capacity > 0 {
					first, has, third := n, int64(1), n+5
					if !flag {
						first = n + 1
						third = n + 6
						if capacity == 1 {
							first, has, third = 0, 0, 0
						}
					}
					second := n + 3
					if !flag {
						second = n + 4
					}
					values = []int64{first, has, 0, second, 1, third, 42, 1}
				}
				for _, v := range values {
					fmt.Fprint(&want, v, " ")
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs with %d slots: moved/empty alternatives, lazy construction, scope cleanup, consuming selector and deterministic reuse", len(rows), capacity)
		})
	}
}
