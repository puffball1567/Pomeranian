package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNativeOperatorRejections(t *testing.T) {
	catalog := nativeOperatorCatalog(t)
	for _, s := range []string{
		`function result():int64{const a=Create(uint64(1));PreIncrement(a);return 42;}`,
		`function result():int64{const a=Create(uint64(1));Complement(a);return int64(Read(a));}`,
		`function result():int64{let a=Create(uint64(1));AddAssign(a,Complement(a));return 42;}`,
		`function result():int64{const a=Create(uint64(1));const f=Call;return int64(f(a,uint64(1)));}`,
	} {
		out, err := generateCPPImport(t, nativeOperatorPrefix+s, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog})
		if err == nil || len(out) != 0 {
			t.Fatal("invalid native operator source accepted", s)
		}
	}
}
func TestCPPFrontendNativeOperatorDiscoveryGuards(t *testing.T) {
	nativeOperatorCatalog(t) // Check the fixture before invoking Clang discovery.
	for _, symbol := range []string{"operator+", "operator!", "operator*", "operator/", "operator,", "operator std::uint64_t"} {
		p := cppbindings.DiscoveryPlan{Version: 1, Header: "number.hpp", Library: "invalid", Functions: []cppbindings.DiscoverySelection{{Name: "Bad", Symbol: "native_operators::Number::" + symbol, NoEscape: true, TrustReason: "Reviewed negative declaration selection."}}}
		if out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeOperatorDirectory}}); err == nil || len(out) != 0 {
			t.Fatal("invalid operator discovery accepted", symbol)
		}
	}
}
func TestCPPFrontendNativeOperatorSignatureGuards(t *testing.T) {
	catalog := nativeOperatorCatalog(t)
	for _, change := range []struct {
		symbol    string
		result    kir.Type
		qualifier string
		params    []kir.Type
	}{{"operator()", kir.TypeBool, "&", nil}, {"operator!", kir.TypeU64, "&", nil}, {"operator*", kir.TypeU64, "&", []kir.Type{kir.TypeU64}}, {"operator/", kir.TypeU64, "&", []kir.Type{kir.TypeU64}}, {"operator[]", kir.TypeU64, "&&", []kir.Type{kir.TypeU64}}} {
		b, err := os.ReadFile(catalog)
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err = json.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		for _, entry := range doc["libraries"].([]any)[0].(map[string]any)["functions"].([]any) {
			f := entry.(map[string]any)
			if f["name"] != "Read" {
				continue
			}
			f["result"] = change.result
			mode := kir.OwnershipBorrow
			if change.qualifier == "&&" {
				mode = kir.OwnershipConsume
			}
			params := []any{map[string]any{"name": "self", "type": kir.NativeObjectType("number.hpp", "native_operators::Number"), "ownership": mode}}
			for _, typ := range change.params {
				params = append(params, map[string]any{"name": "arg", "type": typ})
			}
			f["parameters"] = params
			c := f["contract"].(map[string]any)
			c["symbol"] = change.symbol
			c["receiverQualifier"] = change.qualifier
		}
		b, err = json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		d := t.TempDir()
		path := filepath.Join(d, "bindings.json")
		if err = os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
		raw, err := generateCPPImport(t, `import cpp {Create,Read} from "operators";function result():int64{return 42;}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err != nil {
			t.Fatal(err)
		}
		unit := filepath.Join(d, "invalid.cpp")
		if err = os.WriteFile(unit, enumMapKeyChecked(raw), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20", "-I"+nativeOperatorDirectory).Output()
		var report struct {
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		}
		if err == nil || json.Unmarshal(out, &report) != nil {
			t.Fatal("invalid native operator signature accepted", change.symbol)
		}
		found := false
		for _, f := range report.Findings {
			found = found || f.Code == "PARSE_ERROR"
		}
		if !found {
			t.Fatal("missing Clang parse rejection", string(bytes.TrimSpace(out)))
		}
	}
}
