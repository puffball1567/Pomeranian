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

func TestCPPFrontendNativeReferenceResults(t *testing.T) {
	raw, err := generateCPPImport(t, nativeReferenceSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeReferenceCatalog(t)})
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
		t.Fatal("reference transport", err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			f = fn
		}
		if fn.Name == "Observe" && fn.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("copy borrow inference")
		}
		if fn.Name == "Mutate" && fn.Parameters[0].Ownership != kir.OwnershipBorrowMut {
			t.Fatal("discard mutation inference")
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeReferenceCPP + fmt.Sprintf(`int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);const auto& words=r.%s;const auto narrow=std::bit_cast<std::uint32_t>(r.%s);const auto wide=std::bit_cast<std::uint64_t>(r.%s);const auto& state=r.%s;const auto expected=native_reference(x,y);if(words!=expected.words||narrow!=std::bit_cast<std::uint32_t>(expected.narrow)||wide!=std::bit_cast<std::uint64_t>(expected.wide)||state!=expected.state)return 1;for(auto v:words)std::cout<<v<<' ';std::cout<<narrow<<' '<<wide<<' ';for(auto v:state)std::cout<<v<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "words"), collectionResultSlot(t, f.Result, "narrow"), collectionResultSlot(t, f.Result, "wide"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, pair := range nestedStorageInputs() {
		x, y := uint64(pair[0]), uint64(pair[1])
		fmt.Fprintln(&input, x, y)
		valid := uint64(0)
		if x != 0 {
			valid = 1
		}
		for _, v := range []uint64{valid, uint64(int64(int8(x))), uint64(uint8(x)), uint64(int64(int16(x))), uint64(uint16(x)), uint64(int64(int32(x))), uint64(uint32(x)), uint64(int64(x)), x, x + y + 10, x + y + 8, x + 1, x + 13, x % 4} {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, math.Float32bits(float32(x%65536)*0.25), math.Float64bits(float64(x%1048576)*0.125), "0 5 5 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeReferenceDirectory)
	if !t.Failed() {
		t.Logf("%d pairs / %d complete scalar, enum, floating-bit and lifetime values match handwritten Go and native C++", len(nestedStorageInputs()), 19*len(nestedStorageInputs()))
	}
}
