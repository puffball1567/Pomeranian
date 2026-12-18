package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const verifiedScalarImportSource = `// @koichiro
import cpp {Weighted, Plain, Empty, Flags, EmptyFlags} from "output";
function Evaluate(n:int64):int64 {
 const input:[4]int64=[n,n+1,n-3,n*2];
 const weighted=Weighted(input,n+2,n<0,17);
 const plain=Plain(19,input,n-5,n>=0);
 const empty:[0]int64=[];
 const emptyValue=Empty(n,n<0,23,empty);
 const flags:[3]boolean=[n<0,n==0,n<0];
 const matches=Flags(n%2==0,flags);
 const noFlags:[0]boolean=[];
 const emptyMatches=EmptyFlags(noFlags,n<0);
 return weighted+plain+emptyValue+(matches?3:5)+(emptyMatches?7:11)+input[0];
}
function result():int64{return Evaluate(1);}`

func verifiedScalarCatalog(t *testing.T) string {
	t.Helper()
	parameter := func(name string, typ kir.Type) kir.Value { return kir.Value{Name: name, Type: typ} }
	array := kir.ArrayType(4, kir.TypeI64)
	var bindings []outBinding
	for _, e := range []struct {
		name, symbol string
		params       []kir.Value
		modes        []string
		order        []int
		result       kir.Type
	}{
		{"Weighted", "checked_borrow_weighted", []kir.Value{parameter("values", array), parameter("scale", kir.TypeI64), parameter("negative", kir.TypeBool), parameter("bias", kir.TypeI64)}, []string{"const-buffer", "value", "value", "value"}, []int{4, 0, 1, 2, 3}, kir.TypeI64},
		{"Plain", "checked_borrow_weighted", []kir.Value{parameter("bias", kir.TypeI64), parameter("values", array), parameter("scale", kir.TypeI64), parameter("negative", kir.TypeBool)}, []string{"value", "const-buffer", "value", "value"}, nil, kir.TypeI64},
		{"Empty", "checked_borrow_weighted", []kir.Value{parameter("scale", kir.TypeI64), parameter("negative", kir.TypeBool), parameter("bias", kir.TypeI64), parameter("values", kir.ArrayType(0, kir.TypeI64))}, []string{"value", "value", "value", "const-buffer"}, []int{2, 3, 4, 0, 1}, kir.TypeI64},
		{"Flags", "checked_borrow_flags", []kir.Value{parameter("expected", kir.TypeBool), parameter("values", kir.ArrayType(3, kir.TypeBool))}, []string{"value", "const-buffer"}, []int{2, 0, 1}, kir.TypeBool},
		{"EmptyFlags", "checked_borrow_flags", []kir.Value{parameter("values", kir.ArrayType(0, kir.TypeBool)), parameter("expected", kir.TypeBool)}, []string{"const-buffer", "value"}, []int{1, 2, 0}, kir.TypeBool},
	} {
		bindings = append(bindings, outBinding{Name: e.name, Parameters: e.params, Result: e.result, Contract: kir.ForeignCPP{Header: "verified_scalar_borrow.hpp", Symbol: e.symbol, BorrowParameter: "input", ParameterPassing: e.modes, NativeArgumentOrder: e.order, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "The checked borrow is not a numeric, bounds or whole-library proof."}})
	}
	path := writeOutCatalog(t, bindings)
	header, err := os.ReadFile("testdata/verified_scalar_borrow.hpp")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "verified_scalar_borrow.hpp"), header, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func handwrittenVerifiedScalarImport(n int64) int64 {
	input := [4]int64{n, n + 1, n - 3, n * 2}
	weighted, plain := int64(17), int64(19)
	for _, value := range input {
		weighted += value * (n + 2)
		plain += value * (n - 5)
	}
	if n < 0 {
		weighted = -weighted
	} else {
		plain = -plain
	}
	empty := int64(23)
	if n < 0 {
		empty = -empty
	}
	flags := [3]bool{n < 0, n == 0, n < 0}
	matches := true
	for _, value := range flags {
		matches = matches && value == (n%2 == 0)
	}
	matchValue := int64(5)
	if matches {
		matchValue = 3
	}
	// The native all-match operation over an empty array is true.
	return weighted + plain + empty + matchValue + 7 + input[0]
}

func TestCPPFrontendVerifiedImportScalarArgumentsDifferential(t *testing.T) {
	catalog := verifiedScalarCatalog(t)
	m := verifiedSourceModule(t, verifiedScalarImportSource, sourcecompiler.Options{CPPBindings: catalog})
	evidence, err := kir.CPPImportEvidence(m)
	if err != nil || len(evidence) != 5 {
		t.Fatal("missing checked bindings", evidence, err)
	}
	for _, e := range evidence {
		if e.MemoryFunctions != 2 || e.VerifiedFunctions != 2 {
			t.Fatal("missing checked implementations", e)
		}
	}
	// A verified invocation must not reopen a subsequently changed header.
	if err := os.WriteFile(filepath.Join(filepath.Dir(catalog), "verified_scalar_borrow.hpp"), []byte("#error replaced after verification\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var target string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			target = f.Symbol
		}
	}
	if target == "" || strings.Count(string(cpp), "Koichiro verified borrow:") != 5 || strings.Contains(string(cpp), `#include "verified_scalar_borrow.hpp"`) {
		t.Fatal("lost verified source/native identity or reopened header")
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", target))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-9223372036854775808, -2147483648, -999, -1, 0, 1, 999, 2147483647, 9223372036854775807}
	rng := rand.New(rand.NewSource(193218))
	for len(seeds) < 257 {
		seeds = append(seeds, int64(rng.Uint64()))
	}
	var input, want strings.Builder
	for _, n := range seeds {
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, handwrittenVerifiedScalarImport(n))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d handwritten Go matches per active mode; five bindings, two verified implementations; scalar arguments before/after buffers, native permutations, zero-size arrays", len(seeds))
}

func TestCPPFrontendVerifiedImportScalarArgumentsCompilerMemory(t *testing.T) {
	catalog := verifiedScalarCatalog(t)
	file, err := os.Open(catalog)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := cppbindings.Decode(file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	prelude, err := decoded.Prelude()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "scalar-borrow.prelude")
	if err := os.WriteFile(path, prelude, 0600); err != nil {
		t.Fatal(err)
	}
	checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{verifiedScalarImportSource, false}}, false, "--cpp-prelude", path)
}
