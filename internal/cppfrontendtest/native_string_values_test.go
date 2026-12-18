package cppfrontendtest

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"strings"
	"testing"
)

func nativeStringInputs() [][2]string {
	values := []string{"", "a", "\x00", "a\x00b", "\xff\xc0\xaf", "日本語🙂", strings.Repeat("s", 15), strings.Repeat("t", 16), strings.Repeat("u", 31), strings.Repeat("v", 32), strings.Repeat("large\x00", 171)}
	rng := rand.New(rand.NewSource(29091))
	for i := 0; i < 53; i++ {
		b := make([]byte, i*3)
		for j := range b {
			b[j] = byte(rng.Intn(256))
		}
		values = append(values, string(b))
	}
	var pairs [][2]string
	for i := 0; i < 512; i++ {
		pairs = append(pairs, [2]string{values[i%len(values)], values[(i*17+i/len(values))%len(values)]})
	}
	return pairs
}

func TestCPPFrontendNativeStringValues(t *testing.T) {
	raw, err := generateCPPImport(t, nativeStringValueSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeStringValueCatalog(t)})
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
		want, ok := map[string]kir.OwnershipMode{"Snapshot": kir.OwnershipBorrow, "Write": kir.OwnershipBorrowMut, "Finish": kir.OwnershipConsume}[fn.Name]
		if ok && fn.Parameters[0].Ownership != want {
			t.Fatal("native string ownership inference", fn.Name)
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeStringValueCPP + fmt.Sprintf(`int main(){std::string tx,ty;while(std::cin>>tx>>ty){const auto x=input_text(tx),y=input_text(ty);const auto r=%s(x,y);const auto expected=native_string_reference(x,y);const auto& values=r.%s;const auto& flags=r.%s;const auto& state=r.%s;if(values!=expected.values||flags!=expected.flags||state!=expected.state)return 1;for(const auto& v:values)output_text(v);for(auto v:flags)std::cout<<v<<' ';for(auto v:state)std::cout<<v<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "values"), collectionResultSlot(t, f.Result, "flags"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, p := range nativeStringInputs() {
		x, y := p[0], p[1]
		fmt.Fprintln(&input, "h"+hex.EncodeToString([]byte(x)), "h"+hex.EncodeToString([]byte(y)))
		for _, v := range []string{x, x, x, x, x, x, x, "", y, y + x, y + x, x, y, x + y, y, x, x} {
			fmt.Fprint(&want, "h", hex.EncodeToString([]byte(v)), " ")
		}
		fmt.Fprintln(&want, "1 0 6 6 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeStringValueDirectory)
	if !t.Failed() {
		t.Logf("%d pairs / %d complete values match handwritten Go and C++ including binary string snapshots, non-moving rvalue copies, null empty views and resource release", len(nativeStringInputs()), 21*len(nativeStringInputs()))
	}
}
