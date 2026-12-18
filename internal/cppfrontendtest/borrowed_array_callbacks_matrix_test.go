package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func borrowedArrayMatrixSource() string {
	var b strings.Builder
	for _, f := range collectionFixtures() {
		b.WriteString(strings.NewReplacer("$T", f.name, "$ITEMS", strings.Join(f.items, ","), "$LEFT", f.items[0], "$RIGHT", f.items[1], "$LAST", f.items[4]).Replace(`
class ArrayCell_$T{
 owner:Box<$T>;
 Before(v:$T):$T{const old=boxRead(this.owner);boxWrite(this.owner,v);return old;}
}
function ArrayValues_$T(seed:uint64):[21]$T{
 const xs:[5]$T=[$ITEMS];const before=(new ArrayCell_$T(box($RIGHT))).Before;
 const first=xs.map(before);
 const values:Array<$T>=[$LAST,$RIGHT,$LEFT];const prefix=$LEFT;
 const update=(v:$T,i:int64):$T=>{const ignored=prefix;return before(v);};const second=values.map(update);
 const fold=(a:$T,v:$T):$T=>{before(v);return a;};const sum=values.reduce(fold,before($LEFT));
 const reverse=(a:$T,v:$T):$T=>before(v);const rev=values.reduceRight(reverse,before($RIGHT));
 const pred=(v:$T,i:int64):boolean=>{before(v);return i%2==0;};const selected=values.filter(pred);const after=before($LEFT);
 const found=values.findOr((v:$T,i:int64):boolean=>{before(v);return i==1;},before($RIGHT));const afterFind=before($LEFT);
 const chunks=values.flatMap((v:$T):[2]$T=>[before(v),v]);
 return [...first,...[arrayRead(second,0).value,arrayRead(second,1).value,arrayRead(second,2).value],sum,rev,arrayRead(selected,0).value,arrayRead(selected,1).value,after,found,afterFind,arrayRead(chunks,0).value,arrayRead(chunks,1).value,arrayRead(chunks,2).value,arrayRead(chunks,3).value,arrayRead(chunks,4).value,arrayRead(chunks,5).value];
}
`))
	}
	b.WriteString(`function result():int64{return 0;}`)
	return b.String()
}

// A handwritten Go closure owns one mutable slot shared by every synchronous
// loop. It independently spells out the map/fold/filter/find/flatMap traversal.
func borrowedArrayReferenceTyped[T any](f collectionFixture, seed uint64) []collectionValue {
	xs := []T{}
	for _, v := range f.values(seed) {
		xs = append(xs, v.value.(T))
	}
	state := xs[1]
	before := func(v T) T { old := state; state = v; return old }
	out := []T{}
	for _, v := range xs {
		out = append(out, before(v))
	}
	values := []T{xs[4], xs[1], xs[0]}
	for _, v := range values {
		out = append(out, before(v))
	}
	acc := before(xs[0])
	for _, v := range values {
		before(v)
	}
	out = append(out, acc)
	acc = before(xs[1])
	for i := len(values) - 1; i >= 0; i-- {
		acc = before(values[i])
	}
	out = append(out, acc)
	for i, v := range values {
		before(v)
		if i%2 == 0 {
			out = append(out, v)
		}
	}
	out = append(out, before(xs[0]))
	found := before(xs[1])
	for i, v := range values {
		before(v)
		if i == 1 {
			found = v
			break
		}
	}
	out = append(out, found, before(xs[0]))
	for _, v := range values {
		out = append(out, before(v), v)
	}

	result := make([]collectionValue, len(out))
	for i, v := range out {
		result[i] = collectionToken(v)
	}
	return result
}

func TestCPPFrontendBorrowedArrayCallbacks(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": borrowedArrayMatrixSource()}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var h, input, want strings.Builder
	h.WriteString(`#include <iostream>
#include <bit>
static void Text(const std::string& s){constexpr char digits[]="0123456789abcdef";std::cout<<'h';for(unsigned char c:s)std::cout<<digits[c>>4]<<digits[c&15];}
int main(){std::uint64_t seed;while(std::cin>>seed){`)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&h, `for(auto v:%s(seed)){`, symbols["ArrayValues_"+f.name])
		switch f.name {
		case "string":
			h.WriteString(`Text(v);std::cout<<' ';`)
		case "float32":
			h.WriteString(`std::cout<<std::bit_cast<std::uint32_t>(v)<<' ';`)
		case "float64":
			h.WriteString(`std::cout<<std::bit_cast<std::uint64_t>(v)<<' ';`)
		default:
			h.WriteString(`std::cout<<static_cast<std::uint64_t>(v)<<' ';`)
		}
		h.WriteString("}")
	}
	h.WriteString(`std::cout<<'\n';}}`)
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, f := range collectionFixtures() {
			vs := borrowedArrayReference(f, uint64(seed))
			if len(vs) != 21 {
				t.Fatal("reference length", len(vs))
			}
			for _, v := range vs {
				fmt.Fprint(&want, v.token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d inputs × 12 payload types × 21 exact values", len(lazyOwnerInputs()))
}
func borrowedArrayReference(f collectionFixture, seed uint64) []collectionValue {
	switch f.name {
	case "int8":
		return borrowedArrayReferenceTyped[int8](f, seed)
	case "int16":
		return borrowedArrayReferenceTyped[int16](f, seed)
	case "int32":
		return borrowedArrayReferenceTyped[int32](f, seed)
	case "int64":
		return borrowedArrayReferenceTyped[int64](f, seed)
	case "uint8":
		return borrowedArrayReferenceTyped[uint8](f, seed)
	case "uint16":
		return borrowedArrayReferenceTyped[uint16](f, seed)
	case "uint32":
		return borrowedArrayReferenceTyped[uint32](f, seed)
	case "uint64":
		return borrowedArrayReferenceTyped[uint64](f, seed)
	case "boolean":
		return borrowedArrayReferenceTyped[bool](f, seed)
	case "float32":
		return borrowedArrayReferenceTyped[float32](f, seed)
	case "float64":
		return borrowedArrayReferenceTyped[float64](f, seed)
	case "string":
		return borrowedArrayReferenceTyped[string](f, seed)
	}
	panic("unknown payload fixture")
}
