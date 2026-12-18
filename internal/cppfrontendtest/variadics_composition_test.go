package cppfrontendtest

import (
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func traceFixtureCatalog(t *testing.T) string {
	t.Helper()
	checked, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", "testdata/variadic_order.cpp", "--", "-std=c++20", "-Itestdata").Output()
	var report struct {
		Findings []json.RawMessage `json:"findings"`
	}
	if err != nil || json.Unmarshal(checked, &report) != nil || report.Findings == nil || len(report.Findings) != 0 {
		t.Fatalf("native order fixture Koichiro check: %v %s", err, checked)
	}
	var functions []any
	for _, entry := range []struct{ name, symbol string }{{"Mark", "mark"}, {"Trace", "trace"}, {"Calls", "calls"}} {
		parameters := []kir.Value{}
		if entry.name == "Mark" {
			parameters = append(parameters, kir.Value{Name: "value", Type: kir.TypeI64})
		}
		functions = append(functions, map[string]any{"name": entry.name, "parameters": parameters, "result": kir.TypeI64,
			"contract": kir.ForeignCPP{Header: "variadic_order.hpp", Symbol: "variadic_order::" + entry.symbol, Effects: "stateful", NoThrow: true, Safety: "trusted", TrustReason: "Synchronous scalar-only call-order test fixture."}})
	}
	data, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "variadic_order", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	catalog := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(catalog, data, 0600); err != nil {
		t.Fatal(err)
	}
	return catalog
}

func TestCPPFrontendVariadicsEvaluationOrder(t *testing.T) {
	catalog := traceFixtureCatalog(t)
	source := `import cpp {Mark,Trace,Calls} from "variadic_order";
function weighted(seed:int64,...values:Array<int64>):int64{let total=seed;for(let i:int64=0;i<len(values);i++){total+=arrayRead(values,i).value*(i+1);}return total;}
function pair():Array<int64>{return [Mark(3),Mark(4)];}
function empty():Array<int64>{Mark(6);return [];}
function result():int64{const score=weighted(Mark(1),Mark(2),...pair(),Mark(5),...empty(),Mark(7));return score+Trace()*100+Calls();}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: catalog})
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
	header, err := os.ReadFile("testdata/variadic_order.hpp")
	if err != nil {
		t.Fatal(err)
	}
	cpp = []byte(strings.ReplaceAll(string(cpp), `#include "variadic_order.hpp"`, strings.TrimPrefix(string(header), "#pragma once\n")))
	cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
	// Use an independent Go trace and variadic computation for the expected value.
	var trace, calls int64
	mark := func(value int64) int64 { trace = trace*10 + value; calls++; return value }
	seed := mark(1)
	values := []int64{mark(2)}
	values = append(values, mark(3), mark(4))
	values = append(values, mark(5))
	mark(6)
	values = append(values, mark(7))
	want := handwrittenRestWeighted(seed, values...) + trace*100 + calls
	checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", want), []string{"O0", "O2", "gcc", "asan", "valgrind"})
}

func TestCPPFrontendVariadicsLimits(t *testing.T) {
	frontend := buildFrontend(t)
	for _, count := range []int{0, 1, 64, 65} {
		arguments := strings.TrimSuffix(strings.Repeat("1,", count), ",")
		source := `function count(...values:Array<int64>):int64{return len(values);}function result():int64{return count(` + arguments + `);}`
		data, diagnostic, err := invoke(t, frontend, source)
		if count == 65 {
			if err == nil || len(data) != 0 || !strings.Contains(diagnostic, "exceeds 64 argument segments") {
				t.Fatalf("65-segment rest rejection: %v %s", err, diagnostic)
			}
			continue
		}
		if err != nil || diagnostic != "" {
			t.Fatalf("%d-argument rest call: %v %s", count, err, diagnostic)
		}
		m, err := kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		cpp, err := kir.EmitCPP(m)
		if err != nil {
			t.Fatal(err)
		}
		cpp = append(cpp, []byte(fmt.Sprintf("\n#include <iostream>\nint main(){std::cout<<%s()<<'\\n';}\n", m.Entry))...)
		t.Run(fmt.Sprint(count), func(t *testing.T) { checkMapNativeModes(t, cpp, "", fmt.Sprintf("%d\n", count), []string{"O2"}) })
	}
}

func TestCPPFrontendVariadicsCompilerMemory(t *testing.T) {
	valid := `function sum(seed:int64,...items:Array<int64>):int64{for(let i:int64=0;i<len(items);i++){seed+=arrayRead(items,i).value;}return seed;}function result():int64{const xs:Array<int64> = [1,2];return sum(1,2,...xs,3,...[],4)+sum(0);}`
	checkFrontendCompilerMemoryCases(t, []compilerMemoryCase{
		{valid, false},
		{`function words(...items:Array<string>):string{return arrayRead(items,0).value;}function result():int64{return len(words("0123456789abcdef0123456789abcdef0123456789abcdef"));}`, false},
		{`function sum(...items:Array<int64>):int64{return len(items);}function result():int64{return sum(true);}`, true},
		{`function bad(...items:Array<int64>,x:int64):int64{return x;}function result():int64{return 0;}`, true},
	})
}
