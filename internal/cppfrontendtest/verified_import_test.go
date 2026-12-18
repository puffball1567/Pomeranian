package cppfrontendtest

import (
	"context"
	"encoding/json"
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

const verifiedImportSource = `// @koichiro
import cpp {Sum, Xor, Empty} from "output";
function Evaluate(n:int64):int64{
 const input=[n,n+1,n-3,n*2];const sum=Sum(input);const bits=Xor(input);
 let copy=input;copy[0]=17;const empty:[0]int64=[];const zero=Empty(empty);
 return sum+bits+zero+input[0]+Sum(copy);
}
function result():int64{return Evaluate(1);}`

func verifiedCatalog(t *testing.T, header []byte, parameter string) string {
	t.Helper()
	var functions []outBinding
	for _, entry := range []struct {
		name, symbol string
		size         uint64
	}{{"Sum", "checked_borrow_sum", 4}, {"Xor", "checked_borrow_xor", 4}, {"Empty", "checked_borrow_sum", 0}} {
		functions = append(functions, outBinding{Name: entry.name, Parameters: []kir.Value{{Name: "values", Type: kir.ArrayType(entry.size, kir.TypeI64)}}, Result: kir.TypeI64, Contract: kir.ForeignCPP{Header: "verified_borrow.hpp", Symbol: entry.symbol, BorrowParameter: parameter, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Verification concerns borrow lifetime only, not bounds, linkage or numeric semantics.", ParameterPassing: []string{"const-buffer"}, NoEscape: true}})
	}
	path := writeOutCatalog(t, functions)
	if err := os.WriteFile(filepath.Join(filepath.Dir(path), "verified_borrow.hpp"), header, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}
func verifiedHeader(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile("testdata/verified_borrow.hpp")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func verifiedSourceModule(t *testing.T, source string, options sourcecompiler.Options) kir.Module {
	t.Helper()
	options.Koichiro = os.Getenv("KIR_KOICHIRO")
	options.Emit = "kir"
	data, err := generateCPPImport(t, source, options)
	if err != nil {
		t.Fatal(err)
	}
	// JSON retains obligations, never process-local authorization. Recheck
	// the transported module before asking the ordinary pure emitter to run.
	if _, err = kir.Decode(data); err == nil {
		t.Fatal("JSON silently authorized a required import")
	}
	var m kir.Module
	if err = json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	m, err = kir.VerifyCPPImports(context.Background(), m, kir.CPPVerificationOptions{Koichiro: options.Koichiro, IncludeRoot: filepath.Dir(options.CPPBindings)})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func handwrittenVerifiedImport(n int64) int64 {
	input := [4]int64{n, n + 1, n - 3, n * 2}
	var sum, bits int64
	for _, v := range input {
		sum += v
		bits ^= v
	}
	copy := input
	copy[0] = 17
	var other int64
	for _, v := range copy {
		other += v
	}
	return sum + bits + input[0] + other
}

func TestCPPFrontendVerifiedImportDifferential(t *testing.T) {
	header := verifiedHeader(t)
	catalog := verifiedCatalog(t, header, "input")
	m := verifiedSourceModule(t, verifiedImportSource, sourcecompiler.Options{CPPBindings: catalog})
	evidence, err := kir.CPPImportEvidence(m)
	if err != nil || len(evidence) != 3 {
		t.Fatal("annotation lost", err, evidence)
	}
	// Emission must use the already checked implementation, not reopen a
	// replaceable include after the verifier has authorized it.
	if err = os.WriteFile(filepath.Join(filepath.Dir(catalog), "verified_borrow.hpp"), []byte("#error modified after verification\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(cpp), "Koichiro verified borrow:") != 3 {
		t.Fatal("missing auditable verification markers")
	}
	if strings.Contains(string(cpp), `#include "verified_borrow.hpp"`) || !strings.Contains(string(cpp), "Frozen Koichiro-checked header:") {
		t.Fatal("emitter reopened a replaceable native header")
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "verified_borrow.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	var target string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			target = f.Symbol
		}
	}
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n;while(std::cin>>n)std::cout<<%s(n)<<'\\n';}\n", target))...)
	checkNativeOwnerProgram(t, cpp)
	seeds := []int64{-9223372036854775808, -999, -1, 0, 1, 999, 9223372036854775807}
	rng := rand.New(rand.NewSource(671923))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, rng.Int63()-rng.Int63())
	}
	var input, want strings.Builder
	for _, n := range seeds {
		fmt.Fprintln(&input, n)
		fmt.Fprintln(&want, handwrittenVerifiedImport(n))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d handwritten Go matches per active mode; three required imports share two checked header implementations", len(seeds))
}

func TestCPPFrontendVerifiedImportSyntaxMemory(t *testing.T) {
	catalogFile := verifiedCatalog(t, verifiedHeader(t), "input")
	file, err := os.Open(catalogFile)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := cppbindings.Decode(file)
	file.Close()
	if err != nil {
		t.Fatal(err)
	}
	prelude, err := catalog.Prelude()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "imports.prelude")
	if err = os.WriteFile(path, prelude, 0600); err != nil {
		t.Fatal(err)
	}
	checkFrontendCompilerMemoryMode(t, []compilerMemoryCase{{verifiedImportSource, false}}, false, "--cpp-prelude", path)
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{`// @unknown
import cpp {Sum} from "output";function result():int64{return 0;}`, true},
		{`// @koichiro
function result():int64{return 0;}`, false},
		{`// @koichiro
import {Sum} from "./other";function result():int64{return 0;}`, true},
		{`function result():int64{
// @koichiro
import cpp {Sum} from "output";return 0;}`, true},
	})
}
