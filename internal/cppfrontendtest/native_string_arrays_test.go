package cppfrontendtest

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

// This Go model uses value arrays and ordinary independent string values. It
// does not share catalog metadata, native adapters or generated instructions.
func nativeStringArrayOracle(x, y string) [25][2]string {
	input := [2]string{x, y}
	reverse := [2]string{y, x}
	a := input
	read, reference, rvalue, constRvalue, copy, afterRvalue := a, a, a, a, a, a
	a = reverse
	afterValue := a
	a = input
	afterBorrow := a
	a = reverse
	afterMove := a
	a = input
	afterConst := a
	finished := a
	d := input
	freeRead, freeTake := d, d
	eb := input
	em := input
	em[0], em[1] = em[1], em[0]
	ec := reverse
	stored := input
	g1, g2, g3, g4, afterGlobal := stored, stored, stored, stored, stored
	stored = [2]string{}
	nested := [2][2]string{input, reverse}
	nested[0], nested[1] = nested[1], nested[0]
	return [25][2]string{read, reference, rvalue, constRvalue, copy, afterRvalue, afterValue, afterBorrow, afterMove, afterConst, finished, freeRead, freeTake, eb, em, ec, g1, g2, g3, g4, afterGlobal, nested[0], nested[1], input, reverse}
}

func TestCPPFrontendNativeStringArrays(t *testing.T) {
	raw, err := generateCPPImport(t, nativeStringArraySource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeStringArrayCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	n, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(n)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("string array transport", err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			f = fn
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	cpp, err := kir.EmitCPP(n)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeStringArrayReferenceCPP + fmt.Sprintf(`int main(){std::string tx,ty;while(std::cin>>tx>>ty){const auto x=input_text(tx),y=input_text(ty);const auto r=%s(x,y);const auto expected=string_array_reference(x,y);const auto& values=r.%s;const auto& state=r.%s;if(values!=expected.values||state!=expected.state){std::cerr<<"native string-array mismatch\n";return 1;}for(const auto& row:values)for(const auto& text:row)output_text(text);for(auto v:state)std::cout<<v<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, pair := range nativeStringInputs() {
		x, y := pair[0], pair[1]
		fmt.Fprintln(&input, "h"+hex.EncodeToString([]byte(x)), "h"+hex.EncodeToString([]byte(y)))
		for _, row := range nativeStringArrayOracle(x, y) {
			for _, text := range row {
				fmt.Fprint(&want, "h", hex.EncodeToString([]byte(text)), " ")
			}
		}
		fmt.Fprintln(&want, "0 4 4 1 1 1 1 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeStringArrayDirectory)
	if !t.Failed() {
		t.Log("512 pairs x 57 complete values match handwritten Go and C++: owning array snapshots, four reference-result categories, constructor categories, rvalue isolation, nesting, empty arrays and cleanup")
	}
}
