package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math"
	"strings"
	"testing"
)

func TestCPPFrontendNativeScalarConversions(t *testing.T) {
	raw, err := generateCPPImport(t, scalarConversionSource, sourcecompiler.Options{Emit: "kir", CPPBindings: scalarConversionCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	round, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(round)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("conversion transport", err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			f = fn
		}
		if fn.Name == "Observe" && fn.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("readonly conversion inference")
		}
		if fn.Name == "Mutate" && fn.Parameters[0].Ownership != kir.OwnershipBorrowMut {
			t.Fatal("mutable conversion inference")
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := scalarConversionReference + fmt.Sprintf(`
#include <bit>
#include <iostream>
int main(){std::uint64_t x;while(std::cin>>x){const auto r=%s(x);const auto& words=r.%s;const auto narrow=std::bit_cast<std::uint32_t>(r.%s);const auto wide=std::bit_cast<std::uint64_t>(r.%s);const auto& state=r.%s;const auto expected=conversion_reference(x);if(words!=expected.words||narrow!=std::bit_cast<std::uint32_t>(expected.narrow)||wide!=std::bit_cast<std::uint64_t>(expected.wide)||state!=expected.state)return 1;for(auto v:words)std::cout<<v<<' ';std::cout<<narrow<<' '<<wide<<' ';for(auto v:state)std::cout<<v<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "words"), collectionResultSlot(t, f.Result, "narrow"), collectionResultSlot(t, f.Result, "wide"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, pair := range nestedStorageInputs() {
		x := uint64(pair[0])
		fmt.Fprintln(&input, x)
		valid := uint64(0)
		if x != 0 {
			valid = 1
		}
		words := []uint64{valid, uint64(int64(int8(x))), uint64(uint8(x)), uint64(int64(int16(x))), uint64(uint16(x)), uint64(int64(int32(x))), uint64(uint32(x)), uint64(int64(x)), x, x + 7, x + 12, x + 15}
		for _, v := range words {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, math.Float32bits(float32(x%65536)*0.25), math.Float64bits(float64(x%1048576)*0.125), "0 3 3 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+scalarConversionDirectory)
	if !t.Failed() {
		t.Logf("%d complete rows / %d scalar, float-bit and lifetime values match handwritten C++ per completed native mode", len(nestedStorageInputs()), 17*len(nestedStorageInputs()))
	}
}
