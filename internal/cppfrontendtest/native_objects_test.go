package cppfrontendtest

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func checkNativeOwnerKoichiro(t *testing.T, paths ...string) {
	t.Helper()
	checkNativeOwnerKoichiroFlags(t, nil, paths...)
}

func checkNativeOwnerKoichiroFlags(t *testing.T, flags []string, paths ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	args := append([]string{"--format=json"}, paths...)
	args = append(args, "--", "-std=c++20")
	args = append(args, flags...)
	out, err := exec.CommandContext(ctx, os.Getenv("KIR_KOICHIRO"), args...).Output()
	var report struct {
		Findings []json.RawMessage `json:"findings"`
		Coverage struct {
			UnsafeVouches []json.RawMessage `json:"unsafeVouches"`
		} `json:"coverage"`
	}
	if err != nil || json.Unmarshal(out, &report) != nil || report.Findings == nil || len(report.Findings) != 0 || len(report.Coverage.UnsafeVouches) != 0 {
		t.Fatalf("generated native owner Koichiro gate: %v %s", err, out)
	}
}

func checkNativeOwnerProgram(t *testing.T, cpp []byte) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "native.cpp")
	if err := os.WriteFile(path, append([]byte("// @koichiro\n"), cpp...), 0600); err != nil {
		t.Fatal(err)
	}
	checkNativeOwnerKoichiro(t, path)
}

func nativeCounterCatalog(t *testing.T) string {
	t.Helper()
	out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", "testdata/native_counter.cpp", "--", "-std=c++20", "-Itestdata").Output()
	var report struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if err != nil || json.Unmarshal(out, &report) != nil || report.Findings == nil || len(report.Findings) != 0 {
		t.Fatalf("native counter Koichiro gate: %v %s", err, out)
	}
	owner := kir.NativeObjectType("native_counter.hpp", "native_fixture::Counter")
	var functions []any
	for _, item := range []struct {
		name, op, symbol string
		params           []kir.Value
		result           kir.Type
	}{
		{"Create", "constructor", "native_fixture::Counter", []kir.Value{{Name: "n", Type: kir.TypeI64}}, owner},
		{"Read", "const-method", "read", []kir.Value{{Name: "self", Type: owner}}, kir.TypeI64},
		{"Add", "method", "add", []kir.Value{{Name: "self", Type: owner}, {Name: "n", Type: kir.TypeI64}}, kir.TypeVoid},
	} {
		functions = append(functions, map[string]any{"name": item.name, "parameters": item.params, "result": item.result,
			"contract": kir.ForeignCPP{Header: "native_counter.hpp", Symbol: item.symbol, ObjectOperation: item.op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Move-only vector-backed counter; methods do not retain arguments or throw for a live owner."}})
	}
	data, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "counter", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const nativeCounterSource = `import cpp {Create,Read,Add} from "counter";
type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;
type Alias=Counter;
function inspect(c:Alias):int64{return Read(c);}
function change(c:Counter,n:int64):void{Add(c,n);}
function forward(c:Counter,n:int64):void{change(c,n);}
function take(c:Counter):Counter{Add(c,4);return c;}
function branch(seed:int64):int64{const c=Create(seed);if(seed<0){return Read(c);}return inspect(c);}
function Evaluate(seed:int64):int64{
 let a=Create(seed);const first=inspect(a);forward(a,7);const second=Read(a);
 const moved=a;let b=take(moved);a=Create(seed+2);b=Create(seed+3);change(b,5);
 {const scratch=Create(seed+9);Read(scratch);}
 Create(seed+11);
 const last=Read(a)+Read(b);const chosen=branch(seed);return first+second+last+chosen;
}
function result():int64{return Evaluate(7);}`

func handwrittenNativeCounter(seed int64) int64 {
	type counter struct{ value int64 }
	create := func(n int64) *counter { return &counter{n} }
	read := func(c *counter) int64 { return c.value }
	add := func(c *counter, n int64) { c.value += n }
	a := create(seed)
	first := read(a)
	add(a, 7)
	second := read(a)
	b := a
	add(b, 4)
	a = create(seed + 2)
	b = create(seed + 3)
	add(b, 5)
	scratch := create(seed + 9)
	_ = read(scratch)
	_ = create(seed + 11)
	return first + second + read(a) + read(b) + read(create(seed))
}

func TestCPPFrontendNativeObjectsDifferential(t *testing.T) {
	data, err := generateCPPImport(t, nativeCounterSource, sourcecompiler.Options{Emit: "kir", CPPBindings: nativeCounterCatalog(t)})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	header, err := os.ReadFile("testdata/native_counter.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "native_counter.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	evaluate := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			evaluate = f.Symbol
		}
	}
	if evaluate == "" {
		t.Fatal("missing Evaluate")
	}
	cpp = append(cpp, []byte(fmt.Sprintf(`
#include <iostream>
int main(){std::int64_t seed;while(std::cin>>seed){auto before=native_fixture::created;auto released=native_fixture::released;auto result=%s(seed);std::cout<<result<<' '<<native_fixture::live<<' '<<native_fixture::created-before<<' '<<native_fixture::released-released<<'\n';}}
`, evaluate))...)
	seeds := []int64{-999, -1, 0, 1, 7, 42, 999}
	rng := rand.New(rand.NewSource(91234))
	for i := 0; i < 250; i++ {
		seeds = append(seeds, int64(rng.Intn(2001)-1000))
	}
	var input, want strings.Builder
	for _, seed := range seeds {
		fmt.Fprintln(&input, seed)
		fmt.Fprintf(&want, "%d 0 6 6\n", handwrittenNativeCounter(seed))
	}
	checkNativeOwnerProgram(t, cpp)
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendNativeObjectsRejections(t *testing.T) {
	catalog := nativeCounterCatalog(t)
	prelude := `import cpp {Create,Read,Add} from "counter";type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;function set(c:Counter):void{Add(c,1);}function take(c:Counter):Counter{return c;}`
	for i, body := range []string{
		`const c=Create(1);Add(c,2);return 0;`,
		`const c=Create(1);set(c);return 0;`,
		`let c=Create(1);const moved=take(c);return Read(c);`,
		`let c=Create(1);const moved=c;Add(c,1);return Read(moved);`,
		`let c:Counter;return 0;`,
		`let c=Create(1);let r={c:c};return 0;`,
		`let c=Create(1);let r=[c];return 0;`,
		`const f=Read;return 0;`,
		`const c=Create(1);const f=():int64=>Read(c);return f();`,
		`let c=Create(1);Add(c,Read(c));return 0;`,
		`let c=Create(1);const moved=take(c);set(c);return Read(moved);`,
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			out, err := generateCPPImport(t, prelude+`function result():int64{`+body+`}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog})
			if err == nil || len(out) != 0 {
				t.Fatalf("invalid native owner accepted: %s", body)
			}
		})
	}
}

func TestCPPFrontendNativeObjectsCompilerMemory(t *testing.T) {
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{`type Counter=CppObject<"native_counter.hpp","native_fixture::Counter">;function pass(c:Counter):Counter{return c;}function result():int64{return 0;}`, false},
		{`type Bad=CppObject<"../bad.hpp","Counter">;function result():int64{return 0;}`, true},
		{`type Bad=CppObject<"ok.hpp","Counter<int>">;function result():int64{return 0;}`, true},
		{`type Counter=CppObject<"ok.hpp","Counter">;type Bad={c:Counter};function result():int64{return 0;}`, true},
		{`type Counter=CppObject<"ok.hpp","Counter">;type Bad=(c:Counter)=>int64;function result():int64{return 0;}`, true},
	})
}
