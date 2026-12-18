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

func TestCPPFrontendNativeFreeOperators(t *testing.T) {
	raw, err := generateCPPImport(t, nativeFreeOperatorPrefix+nativeFreeOperatorWork, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeFreeOperatorCatalog(t)})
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
		t.Fatal("free operator canonical transport", err)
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
		case "Inspect":
			if f.Parameters[0].Ownership != kir.OwnershipBorrow {
				t.Fatal("free operator borrow inference")
			}
		case "Modify":
			if f.Parameters[0].Ownership != kir.OwnershipBorrowMut {
				t.Fatal("free operator mutable inference")
			}
		case "Consume":
			if f.Parameters[0].Ownership != kir.OwnershipConsume {
				t.Fatal("free operator consuming inference")
			}
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	driver := fmt.Sprintf(`#include <iostream>
int main(){std::uint64_t x,y;while(std::cin>>x>>y){const auto r=%s(x,y);for(auto v:r.%s)std::cout<<v<<' ';for(auto v:r.%s)std::cout<<v<<' ';std::cout<<'\n';}}`, fn.Symbol, collectionResultSlot(t, fn.Result, "values"), collectionResultSlot(t, fn.Result, "state"))
	var input, want strings.Builder
	for _, p := range nestedStorageInputs() {
		x, y := uint64(p[0]), uint64(p[1])
		fmt.Fprintln(&input, x, y)
		for _, v := range handwrittenNativeFreeOperators(x, y) {
			fmt.Fprint(&want, v, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-I"+nativeFreeOperatorDirectory)
	t.Logf("%d pairs / %d complete Go-modeled payload, lifetime, move and eager-call event values per mode; eight balanced resources, three native moves and one eager RHS event", len(nestedStorageInputs()), len(nestedStorageInputs())*17)
}
func TestCPPFrontendNativeFreeOperatorCLI(t *testing.T) {
	var out, diagnostic bytes.Buffer
	if err := sourcecli.Run("pomeranian", []string{"-I", nativeFreeOperatorDirectory, "-frontend", buildFrontend(t), "-cpp-bindings", nativeFreeOperatorCatalog(t), "-executable", nativeFreeOperatorDirectory + "/main.kirsrc"}, nil, &out, &diagnostic); err != nil {
		t.Fatal(err, diagnostic.String())
	}
	checkMapNativeModes(t, enumMapKeyChecked(out.Bytes()), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeFreeOperatorDirectory)
}
func TestCPPFrontendNativeFreeOperatorCompositions(t *testing.T) {
	catalog := nativeFreeOperatorCatalog(t)
	for _, s := range []string{
		`function result():int64{return int64(Read(Add(Create(uint64(20)),Create(uint64(22)))));}`,
		`function result():int64{let a=Create(uint64(20));a=LeftAdd(uint64(22),a);return int64(Read(a));}`,
		`function result():int64{return int64(Read(Relay(TakeXor(Create(uint64(40)),Create(uint64(2))))));}`,
		`function result():int64{let a=Create(uint64(39));Modify(a);return int64(Consume(a));}`,
		`function result():int64{const a=Create(uint64(21));return Equal(a,a)?int64(Read(Add(a,a))):0;}`,
	} {
		raw, err := generateCPPImport(t, nativeFreeOperatorPrefix+s, sourcecompiler.Options{Emit: "cpp", Executable: true, CPPBindings: catalog})
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(raw), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-I"+nativeFreeOperatorDirectory)
	}
}
