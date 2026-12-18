package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var borrowedSortComparators = []string{"int8", "int16", "int32", "int64"}

func borrowedSortWidthsSource() string {
	var b strings.Builder
	b.WriteString(`class WidthProbe{owner:Box<uint64>;calls:uint64=0;
 Observe(a:int64,b:int64):uint64{const old=boxRead(this.owner);this.calls++;boxWrite(this.owner,old*uint64(1099511628211)+uint64(a+1)*uint64(17)+uint64(b+1));return old;}
`)
	for _, typ := range borrowedSortComparators {
		lo, hi := map[string]string{"int8": "-128", "int16": "-32768", "int32": "-2147483648", "int64": "-9223372036854775808"}[typ], map[string]string{"int8": "127", "int16": "32767", "int32": "2147483647", "int64": "9223372036854775807"}[typ]
		fmt.Fprintf(&b, "Cmp_%s(a:int64,b:int64):%s{const old=this.Observe(a,b);return old%%uint64(3)==0?%s(0):(old%%uint64(2)==0?%s(%s):%s(%s));}\n", typ, typ, typ, typ, lo, typ, hi)
	}
	for _, typ := range dynamicSortKeyTypes {
		expr := typ + "(r)"
		if typ == "boolean" {
			expr = "r%uint64(3)==0"
		}
		if typ == "string" {
			expr = `formatInteger(r%uint64(7))+"\0🐱long-owned-string-012345678901234567890123456789"`
		}
		fmt.Fprintf(&b, "Key_%s(v:int64,i:int64):%s{const r=this.Observe(v,i);return %s;}\n", typ, typ, expr)
	}
	b.WriteString("}\nfunction Widths(seed:uint64,values:Array<int64>):Array<uint64>{let out:Array<uint64>=[];\n")
	for _, typ := range borrowedSortComparators {
		fmt.Fprintf(&b, "{let h=new WidthProbe(box(seed));const ys=values.toSorted(h.Cmp_%s);const data=ys.map((v:int64):uint64=>uint64(v));out=[...out,uint64(len(ys)),...data,h.calls,boxRead(h.owner)];}\n", typ)
	}
	for _, typ := range dynamicSortKeyTypes {
		fmt.Fprintf(&b, "{let h=new WidthProbe(box(seed));const ys=values.toSortedBy(h.Key_%s);const data=ys.map((v:int64):uint64=>uint64(v));out=[...out,uint64(len(ys)),...data,h.calls,boxRead(h.owner)];}\n", typ)
	}
	b.WriteString("return out;}function result():int64{return 0;}")
	return b.String()
}
func borrowedSortKey(typ string, r uint64) any {
	switch typ {
	case "int8":
		return int8(r)
	case "int16":
		return int16(r)
	case "int32":
		return int32(r)
	case "int64":
		return int64(r)
	case "uint8":
		return uint8(r)
	case "uint16":
		return uint16(r)
	case "uint32":
		return uint32(r)
	case "uint64":
		return r
	case "boolean":
		return r%3 == 0
	case "string":
		return strconv.FormatUint(r%7, 10) + collectionTextSuffix
	}
	panic("unknown key type")
}
func borrowedSortWidthsReference(seed uint64, n int) []uint64 {
	values := make([]int64, n)
	for i := range values {
		values[i] = int64(n - i)
	}
	var out []uint64
	appendResult := func(values []int64, state goBorrowedSortState) {
		out = append(out, uint64(len(values)))
		for _, v := range values {
			out = append(out, uint64(v))
		}
		out = append(out, state.calls, state.trace)
	}
	for range borrowedSortComparators {
		state := goBorrowedSortState{trace: seed}
		ys := borrowedMerge(values, func(a, b int64) int64 {
			old := state.observe(a, b)
			if old%3 == 0 {
				return 0
			}
			if old%2 == 0 {
				return -1
			}
			return 1
		})
		appendResult(ys, state)
	}
	for _, typ := range dynamicSortKeyTypes {
		state := goBorrowedSortState{trace: seed}
		keys := make([]any, n)
		indices := make([]int, n)
		for i, v := range values {
			keys[i] = borrowedSortKey(typ, state.observe(v, int64(i)))
			indices[i] = i
		}
		sort.SliceStable(indices, func(i, j int) bool { return dynamicSortCompare(keys[indices[i]], keys[indices[j]]) < 0 })
		ys := make([]int64, n)
		for i, v := range indices {
			ys[i] = values[v]
		}
		appendResult(ys, state)
	}
	return out
}
func TestCPPFrontendBorrowedSortWidths(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": borrowedSortWidthsSource()}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Widths" {
			symbol = f.Symbol
		}
	}
	var input, want strings.Builder
	rows, values := 0, 0
	add := func(seed uint64, n int) {
		fmt.Fprintln(&input, seed, n)
		vs := borrowedSortWidthsReference(seed, n)
		for _, v := range vs {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
		rows++
		values += len(vs)
	}
	for _, seed := range lazyOwnerInputs()[:32] {
		for _, n := range []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 15, 16, 17, 31, 32, 33, 65, 129} {
			add(uint64(seed), n)
		}
	}
	add(0, 4096)
	add(^uint64(0), 4097)
	h := fmt.Sprintf("#include <iostream>\nint main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){std::vector<std::int64_t> values;values.reserve(n);for(std::uint32_t i=0;i<n;++i)values.push_back(n-i);for(auto v:%s(seed,values))std::cout<<v<<' ';std::cout<<'\\n';}}", symbol)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d seed/length observations; %d complete values/mode; all 4 signed comparator widths, 10 total-order key types; empty/singleton and merge boundaries through 4097", rows, values)
}
