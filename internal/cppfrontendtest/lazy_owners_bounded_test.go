package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const lazyBoundedOwnerSource = `
function Take(p:BoundedBox<int64>):int64{const q=p;return boxReadChecked(q).value;}
function Evaluate(seed:int64):[7]int64{
 const n=seed%1000;let p=tryBox(n);
 const before=boxReadChecked(p);
 const changed=n%2==0?boxWriteChecked(p,n+1):boxWriteChecked(p,n+2);
 const choice=n%2==0?boxReadChecked(p):boxReadChecked(p);
 const picked=n%2==0?Take(p):Take(p);
 p=tryBox(n+2);const updated=!boxHas(p)||boxWriteChecked(p,n+3);
 const final=boxHas(p)?boxReadChecked(p):boxReadChecked(p);
 return [before.value,changed?1:0,choice.value,picked,updated?1:0,final.value,final.ok?1:0];
}
function result():int64{return 0;}`

func testLazyBoundedOwners(t *testing.T) {
	for _, capacity := range []uint32{0, 1} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": lazyBoundedOwnerSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded function")
			}
			h := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\\n';}}", symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				values := []int64{0, 0, 0, 0, 1, 0, 0}
				if capacity > 0 {
					v := n + 2
					if n%2 == 0 {
						v = n + 1
					}
					values = []int64{n, 1, v, v, 1, n + 3, 1}
				}
				for _, v := range values {
					fmt.Fprint(&want, v, " ")
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs with %d slots: checked empty/success values, branch-local transfer and automatic slot reuse", len(rows), capacity)
		})
	}
}
