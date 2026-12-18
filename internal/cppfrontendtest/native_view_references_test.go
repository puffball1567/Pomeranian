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

func TestCPPFrontendNativeViewReferences(t *testing.T) {
	raw, err := generateCPPImport(t, nativeViewReferenceSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeViewReferenceCatalog(t)})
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
	n, err := kir.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(n)
	if err != nil || !bytes.Equal(b, again) {
		t.Fatal("view transport", err)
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
	driver := nativeViewReferenceCPP + fmt.Sprintf(`int main(){std::string tx,ty;while(std::cin>>tx>>ty){const auto x=input_text(tx),y=input_text(ty);const auto r=%s(x,y);const auto ref=view_reference(x,y);const auto& values=r.%s;const auto& state=r.%s;if(values!=ref.values||state!=ref.state){std::cerr<<"view reference mismatch\n";return 1;}for(const auto& v:values)output_text(v);for(auto n:state)std::cout<<n<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, p := range nativeStringInputs() {
		x, y := p[0], p[1]
		tail := ""
		if len(x) > 0 {
			tail = x[1:]
		}
		fmt.Fprintln(&input, "h"+hex.EncodeToString([]byte(x)), "h"+hex.EncodeToString([]byte(y)))
		for _, v := range []string{x, x, x, x, y, y, y, x + y, x, x, x, x, y, x + y, tail, x + y, x + y, x + y, x + y, "", "", "", "", x, y} {
			fmt.Fprint(&want, "h", hex.EncodeToString([]byte(v)), " ")
		}
		fmt.Fprintln(&want, "0 4 4 2 1 1 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeViewReferenceDirectory)
	if !t.Failed() {
		t.Logf("512 pairs / %d complete values match handwritten Go and C++: view reference categories, exact constructor categories, consumed owners, temporary descriptors, byte shifts, null views and cleanup", 512*31)
	}
}
