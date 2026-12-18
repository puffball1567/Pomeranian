package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const borrowedArrayOrderSource = borrowedArrayCounter + `
function Order(seed:uint64):[30]int64{
 const before=(new Counter(box(0))).Before;
 const n=int64(seed%uint64(7));const xs:[3]int64=[n+1,n+2,n+3];
 const pred=(v:int64,i:int64):boolean=>{before(v);return i==1;};
 const a=xs.some(pred)?1:0;const av=before(0);
 const b=xs.every(pred)?1:0;const bv=before(0);
 const c=xs.findIndex(pred);const cv=before(0);
 const d=xs.findLastIndex(pred);const dv=before(0);
 const e=xs.countIf(pred);const ev=before(0);
 const f=xs.find(pred);const fv=before(0);
 const g=xs.findLast(pred);const gv=before(0);
 const h=xs.findLastOr(pred,before(8));const hv=before(0);
 const empty:[0]int64=[];const i=empty.some(pred)?1:0;const iv=before(9);
 const j=empty.every(pred)?1:0;const jv=before(10);
 const no=empty.find(pred);const k=no.ok?1:0;const kv=before(11);
 const l=empty.findOr(pred,before(12));const lv=before(0);
 const visit=(v:int64,i:int64):void=>{before(v+i);};xs.forEach(visit);const m=before(0);
 const rows=xs.flatMap((v:int64):[2]int64=>[before(v),v]);const o=before(0);
 return [a,av,b,bv,c,cv,d,dv,e,ev,f.ok?1:0,f.value,fv,g.ok?1:0,g.value,gv,h,hv,i,iv,j,jv,k,kv,l,lv,m,rows[0],rows[5],o];
}
function result():int64{return 0;}`

func borrowedOrderReference(seed uint64) []int64 {
	n := int64(seed % 7)
	xs := []int64{n + 1, n + 2, n + 3}
	state := int64(0)
	before := func(v int64) int64 { old := state; state = v; return old }
	pred := func(v int64, i int) bool { before(v); return i == 1 }
	out := []int64{}
	any := false
	for i, v := range xs {
		if pred(v, i) {
			any = true
			break
		}
	}
	out = append(out, borrowedArrayBoolInt(any), before(0))
	all := true
	for i, v := range xs {
		if !pred(v, i) {
			all = false
			break
		}
	}
	out = append(out, borrowedArrayBoolInt(all), before(0))
	idx := int64(-1)
	for i, v := range xs {
		if pred(v, i) {
			idx = int64(i)
			break
		}
	}
	out = append(out, idx, before(0))
	idx = -1
	for i := len(xs) - 1; i >= 0; i-- {
		if pred(xs[i], i) {
			idx = int64(i)
			break
		}
	}
	out = append(out, idx, before(0))
	count := int64(0)
	for i, v := range xs {
		if pred(v, i) {
			count++
		}
	}
	out = append(out, count, before(0))
	for _, reverse := range []bool{false, true} {
		found := false
		value := int64(0)
		for j := 0; j < len(xs); j++ {
			i := j
			if reverse {
				i = len(xs) - 1 - j
			}
			if pred(xs[i], i) {
				found = true
				value = xs[i]
				break
			}
		}
		out = append(out, borrowedArrayBoolInt(found), value, before(0))
	}
	fallback := before(8)
	for i := len(xs) - 1; i >= 0; i-- {
		if pred(xs[i], i) {
			fallback = xs[i]
			break
		}
	}
	out = append(out, fallback, before(0))
	// Empty input invokes no callback; fallback expressions still run eagerly.
	out = append(out, 0, before(9), 1, before(10), 0, before(11))
	fallback = before(12)
	out = append(out, fallback, before(0))
	for i, v := range xs {
		before(v + int64(i))
	}
	out = append(out, before(0))
	var rows []int64
	for _, v := range xs {
		rows = append(rows, before(v), v)
	}
	out = append(out, rows[0], rows[5], before(0))
	return out
}
func checkBorrowedArrayOrder(t *testing.T, source string) {
	t.Helper()
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Order" {
			symbol = f.Symbol
		}
	}
	var input, want strings.Builder
	for _, s := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(s))
		values := borrowedOrderReference(uint64(s))
		if len(values) != 30 {
			t.Fatal("order reference length", len(values))
		}
		for _, v := range values {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	h := fmt.Sprintf("#include <iostream>\nint main(){std::uint64_t seed;while(std::cin>>seed){for(auto v:%s(seed))std::cout<<v<<' ';std::cout<<'\\n';}}", symbol)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func borrowedArrayBoolInt(v bool) int64 {
	if v {
		return 1
	}
	return 0
}

func TestCPPFrontendBorrowedArrayCallbacksOrder(t *testing.T) {
	checkBorrowedArrayOrder(t, borrowedArrayOrderSource)
}
func borrowedArrayDynamicOrderSource() string {
	return strings.NewReplacer("[3]int64", "Array<int64>", "[0]int64", "Array<int64>", "rows[0]", "arrayRead(rows,0).value", "rows[5]", "arrayRead(rows,5).value").Replace(borrowedArrayOrderSource)
}
func TestCPPFrontendBorrowedArrayCallbacksDynamicOrder(t *testing.T) {
	checkBorrowedArrayOrder(t, borrowedArrayDynamicOrderSource())
}
