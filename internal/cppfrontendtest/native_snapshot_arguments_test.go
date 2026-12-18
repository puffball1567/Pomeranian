package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeSnapshotArguments(t *testing.T) {
	raw, err := generateCPPImport(t, nativeSnapshotArgumentSource(), sourcecompiler.Options{Emit: "kir", CPPBindings: nativeSnapshotArgumentCatalog(t)})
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
		t.Fatal("snapshot argument transport", err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			f = fn
		}
		for _, p := range fn.Parameters {
			if kir.NativeSnapshotType(p.Type) && p.Ownership != kir.OwnershipValue {
				t.Fatal("snapshot became consuming", fn.Name, p)
			}
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	driver := nativeSnapshotArgumentCPP() + fmt.Sprintf(`int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);const auto expected=snapshot_argument_reference(x,y);const auto& words=r.%s;const auto& state=r.%s;if(words!=expected.words||state!=expected.state){std::cerr<<"generated ";for(auto n:words)std::cerr<<n<<' ';for(auto n:state)std::cerr<<n<<' ';std::cerr<<"\nreference ";for(auto n:expected.words)std::cerr<<n<<' ';for(auto n:expected.state)std::cerr<<n<<' ';std::cerr<<'\n';return 1;}for(auto n:words)std::cout<<n<<' ';for(auto n:state)std::cout<<n<<' ';std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "words"), collectionResultSlot(t, f.Result, "state"))
	var input, want strings.Builder
	for _, p := range snapshotArgumentInputs() {
		fmt.Fprintln(&input, p[0], p[1])
		writeSnapshotArgumentGo(&want, p[0], p[1])
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeSnapshotArgumentDirectory)
	if !t.Failed() {
		t.Logf("%d pairs / %d complete values match handwritten Go and C++: scalar/enum/array rvalues, exact IEEE bits, source preservation, overload counts and release", len(snapshotArgumentInputs()), 175*len(snapshotArgumentInputs()))
	}
}
