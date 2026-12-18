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

func TestCPPFrontendNativeFreeValueCalls(t *testing.T) {
	raw, err := generateCPPImport(t, nativeFreeValueSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeFreeValueCatalog(t)})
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
		t.Fatal("free value transport", err)
	}
	var numeric, text kir.Function
	for _, f := range m.Functions {
		if f.Name == "Numeric" {
			numeric = f
		}
		if f.Name == "Texts" {
			text = f
		}
		if f.ForeignCPP != nil && f.ForeignCPP.ObjectOperation != "" {
			t.Fatal("ownerless free call acquired a native owner", f.Name)
		}
	}
	if numeric.Symbol == "" || text.Symbol == "" {
		t.Fatal("missing evaluators")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeFreeValueCPP() + fmt.Sprintf(`int main(){std::uint64_t x,y;std::string tx,ty;while(std::cin>>x>>y>>tx>>ty){const auto a=input_text(tx),b=input_text(ty);const auto r=%s(x,y);const auto expected=numeric_reference(x,y);const auto text=%s(a,b);const auto expectedText=text_reference(a,b);const auto& words=r.%s;const auto& state=r.%s;if(words!=expected.words||state!=expected.state||text!=expectedText){std::cerr<<"free value reference mismatch\n";return 1;}for(auto v:words)std::cout<<v<<' ';for(auto v:state)std::cout<<v<<' ';for(const auto& v:text)output_text(v);std::cout<<'\n';}}`, numeric.Symbol, text.Symbol, collectionResultSlot(t, numeric.Result, "words"), collectionResultSlot(t, numeric.Result, "state"))
	var input, want strings.Builder
	texts := nativeStringInputs()
	for i, p := range snapshotArgumentInputs() {
		x, y := p[0], p[1]
		a, b := texts[i][0], texts[i][1]
		fmt.Fprintln(&input, x, y, "h"+hex.EncodeToString([]byte(a)), "h"+hex.EncodeToString([]byte(b)))
		for kind := range snapshotArgumentLeaves {
			v := snapshotArgumentWord(kind, x)
			for k := 0; k < 6; k++ {
				fmt.Fprint(&want, v, " ")
			}
			for k := 0; k < 6; k++ {
				for _, n := range []uint64{x, y, x + y} {
					fmt.Fprint(&want, snapshotArgumentWord(kind, n), " ")
				}
			}
		}
		for k := 0; k < 6; k++ {
			for _, n := range []uint64{x, y, x + y, x ^ y} {
				fmt.Fprint(&want, n, " ")
			}
		}
		fmt.Fprint(&want, "26 26 26 26 26 ")
		for _, v := range []string{a, a, a, a, a, b, a + b, b, a + b, a + b, a + b, a + b, "", a, b} {
			fmt.Fprint(&want, "h", hex.EncodeToString([]byte(v)), " ")
		}
		fmt.Fprintln(&want)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeFreeValueDirectory)
	if !t.Failed() {
		t.Logf("512 pairs / %d complete values match handwritten Go and C++: four ownerless reference categories, isolated rvalue snapshots, full floating bits/arrays/bytes and stable native strings", 512*(312+5+15))
	}
}
