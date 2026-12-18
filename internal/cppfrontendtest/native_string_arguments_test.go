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

func TestCPPFrontendNativeStringArguments(t *testing.T) {
	raw, err := generateCPPImport(t, nativeStringArgumentSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeStringArgumentCatalog(t)})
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
		t.Fatal("native string transport", err)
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
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeStringArgumentCPP + fmt.Sprintf(`int main(){std::string tx,ty;while(std::cin>>tx>>ty){const auto x=input_text(tx),y=input_text(ty);const auto r=%s(x,y);const auto expected=string_argument_reference(x,y);const auto& values=r.%s;const auto& flags=r.%s;const auto& state=r.%s;if(values!=expected.values||flags!=expected.flags||state!=expected.state)return 1;for(const auto& v:values)output_text(v);for(auto v:flags)std::cout<<v<<' ';for(auto v:state)std::cout<<v<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "flags"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, p := range nativeStringInputs() {
		x, y := p[0], p[1]
		fmt.Fprintln(&input, "h"+hex.EncodeToString([]byte(x)), "h"+hex.EncodeToString([]byte(y)))
		for _, v := range []string{x, y, x + y, y, x, x + y, x, y, x + y, x, y, x + y, x + y, x + y, x + y, x, y, x + y} {
			fmt.Fprint(&want, "h", hex.EncodeToString([]byte(v)), " ")
		}
		fmt.Fprintln(&want, "1 0 6 6 5 5 5 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeStringArgumentDirectory)
	if !t.Failed() {
		t.Logf("%d pairs / %d complete values match handwritten Go and C++ including exact overload selection, source preservation and owner release", len(nativeStringInputs()), 25*len(nativeStringInputs()))
	}
}
