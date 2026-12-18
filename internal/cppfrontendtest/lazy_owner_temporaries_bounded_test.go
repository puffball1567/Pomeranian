package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const lazyOwnerTemporaryBoundedSource = `
type Checked={ok:boolean,value:int64};
function Read(p:BoundedBox<int64>):Checked{return boxReadChecked(p);}
function Take(p:BoundedBox<int64>):Checked{const owned=p;return boxReadChecked(owned);}
function Has(p:BoundedBox<int64>):boolean{return boxHas(p);}
function Evaluate(seed:int64):[12]int64{
 const n=seed%1000;const flag=n%2==0;
 const first=flag?Read(tryBox(n)):Read(tryBox(n+1));
 const passed=flag?Take(tryBox(n+2)):Read(flag?tryBox(n+3):tryBox(n+4));
 const andBoth=Has(tryBox(n))&&Has(tryBox(n+1));
 const orBoth=Has(tryBox(n))||Has(tryBox(n+1));
 const guarded=Has(tryBox(n))?Read(tryBox(n+5)):Read(tryBox(n+6));
 const final=tryBox(42);const reused=boxReadChecked(final);
 return [first.ok?1:0,first.value,passed.ok?1:0,passed.value,andBoth?1:0,orBoth?1:0,guarded.ok?1:0,guarded.value,reused.ok?1:0,reused.value,flag?1:0,boxHas(final)?1:0];
}
function result():int64{return 0;}`

func testLazyOwnerTemporaryBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": lazyOwnerTemporaryBoundedSource}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded temporary evaluation")
			}
			h := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n){for(auto v:%s(n))std::cout<<v<<' ';std::cout<<'\\n';}}", symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				values := handwrittenLazyBoundedTemporaries(seed, capacity)
				for _, v := range values {
					fmt.Fprint(&want, v, " ")
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: complete checked values, short-circuit full-expression lifetime, selected guard cleanup and statement-by-statement slot reuse", len(rows), capacity)
		})
	}
}

// Model native temporary scopes explicitly; Go GC timing is not pool semantics.
func handwrittenLazyBoundedTemporaries(seed int64, capacity uint32) [12]int64 {
	n := seed % 1000
	flag := n%2 == 0
	var result [12]int64
	if flag {
		result[10] = 1
	}
	if capacity == 0 {
		return result
	}
	first, passed := n, n+2
	if !flag {
		first, passed = n+1, n+4
	}
	result = [12]int64{1, first, 1, passed, 0, 1, 1, n + 5, 1, 42, result[10], 1}
	// The first const-reference argument temporary remains alive to the end
	// of the && full expression, so its RHS needs a second pool slot.
	if capacity >= 2 {
		result[4] = 1
	}
	return result
}
