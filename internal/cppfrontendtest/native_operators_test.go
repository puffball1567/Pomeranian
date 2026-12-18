package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecli"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendNativeOperators(t *testing.T) {
	raw, err := generateCPPImport(t, nativeOperatorPrefix+nativeOperatorWork, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeOperatorCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	round, err := kir.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(round)
	if err != nil || !bytes.Equal(encoded, again) {
		t.Fatal("operator transport", err)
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
		switch f.Name {
		case "Observe":
			if f.Parameters[0].Ownership != kir.OwnershipBorrow {
				t.Fatal("operator borrow inference")
			}
		case "Mutate":
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("operator mutation inference")
			}
		case "Finish":
			if f.Parameters[0].Ownership != kir.OwnershipConsume {
				t.Fatal("operator consume inference")
			}
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	h := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);for(auto v:r.%s)std::cout<<v<<' ';for(auto v:r.%s)std::cout<<v<<' ';std::cout<<'\n';}}`, fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "state"))
	var input, want strings.Builder
	for _, pair := range nestedStorageInputs() {
		x, y := uint64(pair[0]), uint64(pair[1])
		fmt.Fprintln(&input, x, y)
		for _, v := range handwrittenNativeOperators(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		fmt.Fprintln(&want, "2 ")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+nativeOperatorDirectory)
	t.Logf("%d input pairs × 14 complete Go-modeled payload/lifetime values and two native receiver/helper moves per mode; four created/released resources, zero live owners", len(nestedStorageInputs()))
}
func TestCPPFrontendNativeOperatorCLI(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-I", nativeOperatorDirectory, "-frontend", buildFrontend(t), "-cpp-bindings", nativeOperatorCatalog(t), "-executable", nativeOperatorDirectory + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeOperatorDirectory)
}
