package cppfrontendtest

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/cppbindings"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNativeFreeOperatorRejections(t *testing.T) {
	catalog := nativeFreeOperatorCatalog(t)
	for _, s := range []string{
		`function result():int64{const a=Create(uint64(1));AddAssign(a,uint64(2));return 42;}`,
		`function result():int64{const a=Create(uint64(1));const b=Relay(a);return int64(Read(a));}`,
		`function result():int64{let a=Create(uint64(1));const b=TakeXor(a,a);return 42;}`,
		`function result():int64{let a=Create(uint64(1));AddAssign(a,Consume(a));return 42;}`,
		`function result():int64{const a=Create(uint64(1));const b=Create(uint64(2));const f=Add;return int64(Read(f(a,b)));}`,
		`function result():int64{const a=Create(uint64(1));if(true){const b=Relay(a);}return int64(Read(a));}`,
	} {
		if out, err := generateCPPImport(t, nativeFreeOperatorPrefix+s, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog}); err == nil || len(out) != 0 {
			t.Fatal("invalid free operator source accepted", s)
		}
	}
	nativeFreeOperatorCatalog(t)
	for _, symbol := range []string{"free_ops::operator+", "free_ops::operator/", "free_ops::operator*", "free_ops::operator[]", "operator bool", "free_ops::operator+;injected()"} {
		p := cppbindings.DiscoveryPlan{Version: 1, Header: "number.hpp", Library: "invalid", Functions: []cppbindings.DiscoverySelection{{Name: "Bad", Symbol: symbol, NoEscape: true, TrustReason: "Reviewed negative free operator selection."}}}
		if out, err := cppbindings.Discover(context.Background(), p, cppbindings.DiscoveryOptions{IncludeDirs: []string{nativeFreeOperatorDirectory}}); err == nil || len(out) != 0 {
			t.Fatal("invalid free operator discovery accepted", symbol)
		}
	}
}
func TestCPPFrontendNativeFreeOperatorSignatureGuards(t *testing.T) {
	catalog := nativeFreeOperatorCatalog(t)
	for _, symbol := range []string{"free_ops::operator/", "free_ops::operator*", "free_ops::operator-", "free_ops::operator+"} {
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
			if f["name"] == "AddScalar" {
				f["contract"].(map[string]any)["symbol"] = symbol
				if symbol == "free_ops::operator+" {
					f["result"] = "bool"
				}
			}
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
		raw, err := generateCPPImport(t, `import cpp {AddScalar} from "operators";function result():int64{return 42;}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: path})
		if err != nil {
			t.Fatal(err)
		}
		unit := filepath.Join(d, "invalid.cpp")
		if err = os.WriteFile(unit, enumMapKeyChecked(raw), 0600); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", unit, "--", "-std=c++20", "-I"+nativeFreeOperatorDirectory).Output()
		var report struct {
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		}
		if err == nil || json.Unmarshal(out, &report) != nil {
			t.Fatal("invalid free operator signature accepted", symbol)
		}
		found := false
		for _, f := range report.Findings {
			found = found || f.Code == "PARSE_ERROR"
		}
		if !found {
			t.Fatal("missing native parse rejection", string(bytes.TrimSpace(out)))
		}
	}
}
