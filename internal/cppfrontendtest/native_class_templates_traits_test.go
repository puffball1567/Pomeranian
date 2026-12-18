package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNativeClassTemplateTraits(t *testing.T) {
	nativeClassTemplateCatalog(t)
	for _, x := range []struct {
		name string
		args []kir.ForeignTemplateArgument
	}{
		{"ThrowingMove", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}}},
		{"ThrowingConstructor", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeI64}}},
		{"Cell", append(nativeClassTemplateArgs(kir.TypeI64), kir.ForeignTemplateArgument{Kind: "type", Type: kir.TypeI64})},
	} {
		t.Run(x.name, func(t *testing.T) {
			owner := kir.NativeObjectTemplateType("native_class_templates.hpp", "class_templates::"+x.name, x.args)
			contract := kir.ForeignCPP{Header: "native_class_templates.hpp", Symbol: "class_templates::" + x.name, ObjectOperation: "constructor", Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Static-only incompatible native trait fixture; never executed."}
			doc := map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "traits", "functions": []any{map[string]any{"name": "Create", "parameters": []kir.Value{}, "result": owner, "contract": contract}}}}}
			encoded, err := json.Marshal(doc)
			if err != nil {
				t.Fatal(err)
			}
			catalog := filepath.Join(t.TempDir(), "bindings.json")
			if err := os.WriteFile(catalog, encoded, 0600); err != nil {
				t.Fatal(err)
			}
			cpp, err := generateCPPImport(t, `import cpp {Create} from "traits";function result():int64{const value=Create();return 42;}`, sourcecompiler.Options{Emit: "cpp", CPPBindings: catalog})
			if err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(t.TempDir(), "traits.cpp")
			if err := os.WriteFile(p, append([]byte("// @koichiro\n"), enumMapKeyChecked(cpp)...), 0600); err != nil {
				t.Fatal(err)
			}
			out, err := exec.Command(os.Getenv("KIR_KOICHIRO"), "--format=json", p, "--", "-std=c++20", "-Itestdata").Output()
			var report struct {
				Findings []struct {
					Code string `json:"code"`
				}
			}
			if err == nil || json.Unmarshal(out, &report) != nil {
				t.Fatal("invalid native traits accepted", err, string(out))
			}
			found := false
			for _, f := range report.Findings {
				found = found || f.Code == "PARSE_ERROR"
			}
			if !found {
				t.Fatal("expected native compile-time rejection", string(out))
			}
		})
	}
	t.Log("throwing move/constructor and wrong template arity rejected by the static pre-compilation gate; no invalid native program executes")
}
