package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeNestedClasses(t *testing.T) {
	raw, err := generateCPPImport(t, nativeNestedSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeNestedCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			fn = f
		}
		if f.Name == "Observe" && f.Parameters[0].Ownership != kir.OwnershipBorrow {
			t.Fatal("alias borrow inference", f)
		}
		if f.Name == "Forward" && f.Parameters[0].Ownership != kir.OwnershipConsume {
			t.Fatal("alias consume inference", f)
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	var h, input, want strings.Builder
	h.WriteString("#include <iostream>\nint main(){std::uint64_t seed;while(std::cin>>seed){const auto r=" + fn.Symbol + "(seed);")
	for _, field := range []string{"values", "identity", "state"} {
		fmt.Fprintf(&h, "for(auto v:r.%s)std::cout<<static_cast<std::uint64_t>(v)<<' ';", collectionResultSlot(t, fn.Result, field))
	}
	h.WriteString("std::cout<<'\\n';}}")
	for _, seed := range lazyOwnerInputs() {
		fmt.Fprintln(&input, uint64(seed))
		for _, v := range handwrittenNativeNested(uint64(seed)) {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, "2 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h.String()...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+nativeNestedDirectory)
	t.Logf("%d observations / %d Go-modeled payload, identity and lifetime values plus %d native move assertions per mode; three balanced heap owners and two native moves", len(lazyOwnerInputs()), len(lazyOwnerInputs())*14, len(lazyOwnerInputs()))
}
