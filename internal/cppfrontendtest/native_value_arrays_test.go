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

func TestCPPFrontendNativeValueArrays(t *testing.T) {
	raw, err := generateCPPImport(t, nativeValueArraySource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeValueArrayCatalog(t)})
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
		t.Fatal("native array transport", err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			f = fn
		}
		want, ok := map[string]kir.OwnershipMode{"Snapshot": kir.OwnershipBorrow, "ReplaceValues": kir.OwnershipBorrowMut, "Finish": kir.OwnershipConsume}[fn.Name]
		if ok && fn.Parameters[0].Ownership != want {
			t.Fatal("array receiver ownership inference", fn.Name)
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeValueArrayCPP + fmt.Sprintf(`int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);const auto expected=native_array_reference(x,y);const auto& words=r.%s;const auto& narrow=r.%s;const auto& wide=r.%s;const auto& empty=r.%s;const auto& state=r.%s;if(words!=expected.words||narrow!=expected.narrow||wide!=expected.wide||empty!=expected.empty||state!=expected.state)return 1;for(auto v:words)std::cout<<v<<' ';for(auto v:narrow)std::cout<<std::bit_cast<std::uint32_t>(v)<<' ';for(auto v:wide)std::cout<<std::bit_cast<std::uint64_t>(v)<<' ';for(auto v:state)std::cout<<v<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "words"), collectionResultSlot(t, f.Result, "narrow"), collectionResultSlot(t, f.Result, "wide"), collectionResultSlot(t, f.Result, "empty"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		writeNativeArrayGo(&want, x, y)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeValueArrayDirectory)
	if !t.Failed() {
		t.Logf("%d pairs / %d complete values match handwritten Go and C++: scalar/enum array copies, four reference categories, array inputs, empty/nested arrays and resource release", len(nestedStorageInputs()), 208*len(nestedStorageInputs()))
	}
}

func writeNativeArrayGo(w *strings.Builder, x, y uint64) {
	// Go computes each complete three-element value independently of generated C++.
	for kind := 0; kind < 10; kind++ {
		for mode := 0; mode < 5; mode++ {
			for k := uint64(0); k < 3; k++ {
				n := x + k
				var v uint64
				switch kind {
				case 0:
					if n != 0 {
						v = 1
					}
				case 1:
					v = uint64(int64(int8(n)))
				case 2:
					v = uint64(uint8(n))
				case 3:
					v = uint64(int64(int16(n)))
				case 4:
					v = uint64(uint16(n))
				case 5:
					v = uint64(int64(int32(n)))
				case 6:
					v = uint64(uint32(n))
				case 7:
					v = uint64(int64(n))
				case 8:
					v = n
				case 9:
					v = n % 4
				}
				fmt.Fprint(w, v, " ")
			}
		}
	}
	for _, v := range []uint64{x, y, x + y, y, x, x ^ y, y + 1, x, x ^ y, y, x, x ^ y, y + 1, x + 1, (x ^ y) + 1, x + y, (x + 1) + x, (x + 2) + (x ^ y), y, x, x ^ y, x, x + 1, x + 2, x + 3} {
		fmt.Fprint(w, v, " ")
	}
	for mode := 0; mode < 5; mode++ {
		for k := uint64(0); k < 3; k++ {
			fmt.Fprint(w, math.Float32bits(float32((x+k)%65536)*0.25), " ")
		}
	}
	for mode := 0; mode < 5; mode++ {
		for k := uint64(0); k < 3; k++ {
			fmt.Fprint(w, math.Float64bits(float64((x+k)%1048576)*0.125), " ")
		}
	}
	fmt.Fprintln(w, "0 27 27 ")
}
