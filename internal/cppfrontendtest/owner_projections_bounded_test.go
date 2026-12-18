package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const ownerProjectionBoundedSource = `
import {Fresh,Read} from "./resources.kirsrc";
function EvaluateBounded(seed:int64):string{
 const n=seed%1000;const flag=n%2==0;const r=Fresh(n);const s=Fresh(n+10);
 const a=(flag?r.tag:s.tag)+boxReadChecked(tryBox(n+1)).value;
 const b=(flag?Read(r.owner):Read(s.second))+boxReadChecked(tryBox(n+2)).value;
 const c=Fresh(n+20).tag+boxReadChecked(tryBox(n+3)).value;
 const text=boxHas(tryBox(n))?Fresh(n+30).label:Fresh(n+40).meta.text;
 const andValue=boxRead(r.gate)&&boxHas(tryBox(n));
 const orValue=boxRead(r.gate)||boxHas(tryBox(n));
 const last=boxReadChecked(tryBox(42));
 const values:[7]int64=[a,b,c,last.ok?1:0,last.value,andValue?1:0,orValue?1:0];
 return values.map((v:int64):string=>formatInteger(v)).join("|")+"|"+text;
}
function result():int64{return 0;}`

func testOwnerProjectionBounded(t *testing.T) {
	for _, capacity := range []uint32{0, 1, 2} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			files := map[string]string{"resources.kirsrc": ownerProjectionHelpers, "main.kirsrc": ownerProjectionBoundedSource}
			m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{BoxSlots: &capacity})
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
				t.Fatal("missing bounded projection evaluator")
			}
			h := fmt.Sprintf(`
#include <iostream>
static void Text(const std::string& s){constexpr char hex[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<hex[c>>4]<<hex[c&15];}
int main(){std::int64_t n;while(std::cin>>n){Text(%s(n));std::size_t live=0;for(const auto& slot:kir_box_slots)live+=slot.occupied.load()?1:0;std::cout<<' '<<live<<'\n';}}`, symbol)
			var input, want strings.Builder
			rows := lazyOwnerInputs()
			for _, seed := range rows {
				fmt.Fprintln(&input, seed)
				fmt.Fprintln(&want, collectionToken(handwrittenOwnerProjectionBounded(seed, capacity)).token, 0)
			}
			checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			t.Logf("%d inputs at capacity %d: ordered copyable projections, scalar field borrows, temporary metadata cleanup, full NUL labels and zero live slots", len(rows), capacity)
		})
	}
}

func handwrittenOwnerProjectionBounded(seed int64, capacity uint32) string {
	n := seed % 1000
	flag := n%2 == 0
	r, s := projectionReferenceFresh(n), projectionReferenceFresh(n+10)
	a, b, c := s.tag, s.second, projectionReferenceFresh(n+20).tag
	if flag {
		a, b = r.tag, r.owner
	}
	lastOK, last, andValue, orValue := int64(0), int64(0), int64(0), int64(0)
	text := projectionReferenceFresh(n + 40).metaText
	if flag {
		orValue = 1
	}
	if capacity > 0 {
		a, b, c = a+n+1, b+n+2, c+n+3
		lastOK, last, orValue = 1, 42, 1
		if flag {
			andValue = 1
		}
		text = projectionReferenceFresh(n + 30).label
	}
	values := []int64{a, b, c, lastOK, last, andValue, orValue}
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.FormatInt(value, 10)
	}
	return strings.Join(parts, "|") + "|" + text
}
