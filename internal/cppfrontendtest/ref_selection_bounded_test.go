package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const refSelectionBoundedSource = `import {Fresh} from "./resources.kirsrc";import {ReadView} from "./views.kirsrc";
function EvaluateBounded(seed:int64):string{
 const n=seed%1000;let r=Fresh(n);let s=Fresh(n+10);const flag=n%2==0;let first=0;let second=0;let text="";
 {const empty:Ref<int64>=null;const view=flag?boxRef(r.owner):boxRef(s.owner);const optional=flag?view:empty;first=ReadView(view)+boxReadChecked(tryBox(n+1)).value;
  second=ReadView(flag?boxRef(r.second):boxRef(s.second))+boxReadChecked(tryBox(n+2)).value;
  text=refHas(optional)&&boxHas(tryBox(n))?r.label:r.meta.text;}
 r.owner=box(n+3);s.owner=box(n+4);const last=boxReadChecked(tryBox(42));
 const values:[5]int64=[first,second,boxRead(r.owner),last.value,last.ok?1:0];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+text;
}function result():int64{return 0;}`

func testRefSelectionBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": refSelectionBoundedSource, "resources.kirsrc": ownerProjectionHelpers, "views.kirsrc": fieldRefHelpers}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t seed;while(std::cin>>seed){Text(%s(seed));std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<' '<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				n := seed % 1000
				r := projectionReferenceFresh(n)
				selected := selectedRefScalar(seed)
				values := []int64{selected, selected + 1, n + 3, 0, 0}
				text := r.metaText
				if capacity > 0 {
					values = []int64{selected + n + 1, selected + n + 3, n + 3, 42, 1}
					if n%2 == 0 {
						text = r.label
					}
				}
				parts := make([]string, len(values))
				for i, v := range values {
					parts[i] = strconv.FormatInt(v, 10)
				}
				fmt.Fprintln(&want, collectionToken(strings.Join(parts, "|")+"|"+text).token, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: staged field observations, post-scope replacement and zero occupied slots", len(rows), capacity)
		})
	}
}
