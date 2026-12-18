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

func TestCPPFrontendNativeFreeReferenceResults(t *testing.T) {
	raw, err := generateCPPImport(t, nativeFreeReferenceSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeFreeReferenceCatalog(t)})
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
		t.Fatal("free reference transport", err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			f = fn
		}
		want, ok := map[string]kir.OwnershipMode{"Snapshot": kir.OwnershipBorrow, "Change": kir.OwnershipBorrowMut, "Finish": kir.OwnershipConsume}[fn.Name]
		if ok && fn.Parameters[0].Ownership != want {
			t.Fatal("free/static reference ownership inference", fn.Name)
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeFreeReferenceCPP + fmt.Sprintf(`int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);const auto expected=native_free_reference(x,y);const auto& words=r.%s;const auto& narrow=r.%s;const auto& wide=r.%s;const auto& state=r.%s;if(words!=expected.words||narrow!=expected.narrow||wide!=expected.wide||state!=expected.state)return 1;for(auto v:words)std::cout<<v<<' ';for(auto v:narrow)std::cout<<std::bit_cast<std::uint32_t>(v)<<' ';for(auto v:wide)std::cout<<std::bit_cast<std::uint64_t>(v)<<' ';for(auto v:state)std::cout<<v<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "words"), collectionResultSlot(t, f.Result, "narrow"), collectionResultSlot(t, f.Result, "wide"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		valid := uint64(0)
		if x != 0 {
			valid = 1
		}
		for _, v := range []uint64{valid, uint64(int64(int8(x))), uint64(uint8(x)), uint64(int64(int16(x))), uint64(uint16(x)), uint64(int64(int32(x))), uint64(uint32(x)), uint64(int64(x)), x, x % 4} {
			for i := 0; i < 4; i++ {
				fmt.Fprint(&want, v, " ")
			}
		}
		chosen, picked := y, y+2
		if y&1 != 0 {
			chosen = x + y + 7
			picked = x + 1
		}
		for _, v := range []uint64{x + y, x + y + 7, chosen, chosen, y + 3, picked, x + 3, x + 4} {
			fmt.Fprint(&want, v, " ")
		}
		narrow := math.Float32bits(float32(x%65536) * 0.25)
		wide := math.Float64bits(float64(x%1048576) * 0.125)
		fmt.Fprintln(&want, narrow, narrow, narrow, narrow, wide, wide, wide, wide, "0 30 30 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeFreeReferenceDirectory)
	if !t.Failed() {
		t.Logf("%d pairs / %d complete values match handwritten Go and C++: four free reference categories, static calls, overloads, multiple borrowed/consumed owners and resource release", len(nestedStorageInputs()), 59*len(nestedStorageInputs()))
	}
}
