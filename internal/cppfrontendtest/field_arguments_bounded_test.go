package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const fieldArgumentBoundedSource = `
import cpp {Reset,Step,Count} from "argument_trace";
import {Fresh,ViewBox,UpdateBox,TakePacket} from "./fields.kirsrc";
function EvaluateFieldBounded(seed:int64):[6]int64{
 Reset();const n=seed%1000;let a=0;let b=0;let c=0;
 {let r=Fresh(n);const q=tryBox(n+10);
 a=UpdateBox(r.left,Step(1,boxReadChecked(q).value));
 const second=tryBox(n+20);b=ViewBox(r.right,Step(2,boxReadChecked(second).value));
 c=TakePacket(r,Step(3,boxReadChecked(q).value));}
 const last=boxReadChecked(tryBox(42));return [a,b,c,last.value,last.ok?1:0,Count()];
}function result():int64{return 0;}`

func testFieldArgumentBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": fieldArgumentBoundedSource, "fields.kirsrc": fieldArgumentHelpers}, "main.kirsrc", sourcecompiler.Options{CPPBindings: ownerArgumentCatalog(t), BoxSlots: &capacity})
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			symbol := ""
			for _, f := range m.Functions {
				if f.Name == "EvaluateFieldBounded" {
					symbol = f.Symbol
				}
			}
			if symbol == "" {
				t.Fatal("missing bounded field evaluator")
			}
			h := fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			for _, seed := range lazyOwnerInputs() {
				n := seed % 1000
				q, second, last, ok := int64(0), int64(0), int64(0), int64(0)
				if capacity > 0 {
					q = n + 10
					last = 42
					ok = 1
				}
				if capacity > 1 {
					second = n + 20
				}
				fmt.Fprintln(&input, seed)
				fmt.Fprintln(&want, n+q, n+1+second, 3*n+3+2*q, last, ok, 3, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			t.Logf("%d Go inputs at capacity %d: field mutation/read borrows, bounded sibling observations, whole-packet consumption, slot reuse and zero occupied slots", len(lazyOwnerInputs()), capacity)
		})
	}
}
