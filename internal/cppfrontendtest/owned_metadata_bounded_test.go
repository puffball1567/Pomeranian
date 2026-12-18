package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const ownedMetadataBoundedSource = `import {Fresh} from "./resources.kirsrc";
function EvaluateBounded(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;let r=Fresh(n);
 r.tag+=boxReadChecked(tryBox(n+1)).value;
 r.data[flag?0:1]=r.tag+boxReadChecked(tryBox(n+2)).value;
 r.label+=boxHas(tryBox(n))?"|yes":"|no";
 r.meta.text=boxHas(tryBox(n))?r.label:r.meta.text;
 const last=boxReadChecked(tryBox(42));
 const values:[6]int64=[r.tag,r.data[0],r.data[1],last.value,last.ok?1:0,boxRead(r.owner)];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+r.label+"|"+r.meta.text;
}function result():int64{return 0;}`

func handwrittenOwnedMetadataBounded(seed int64, capacity uint32) string {
	n := seed % 1000
	r := projectionReferenceFresh(n)
	last, ok := int64(0), int64(0)
	extra := int64(0)
	suffix := "|no"
	if capacity > 0 {
		r.tag += n + 1
		extra = n + 2
		last, ok = 42, 1
		suffix = "|yes"
	}
	index := 1
	if n%2 == 0 {
		index = 0
	}
	r.data[index] = r.tag + extra
	r.label += suffix
	if capacity > 0 {
		r.metaText = r.label
	}
	values := []int64{r.tag, r.data[0], r.data[1], last, ok, r.owner}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + r.label + "|" + r.metaText
}

func testOwnedMetadataBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			m := standardTextModule(t, map[string]string{"main.kirsrc": ownedMetadataBoundedSource, "resources.kirsrc": ownerProjectionHelpers}, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				fmt.Fprintln(&want, collectionToken(handwrittenOwnedMetadataBounded(seed, capacity)).token, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: complete metadata/string results and zero occupied slots", len(rows), capacity)
		})
	}
}
