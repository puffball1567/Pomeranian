package cppfrontendtest

import (
	"encoding/json"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"testing"
)

func TestCPPFrontendNativeClassTemplateCopyable(t *testing.T) {
	owner := kir.NativeObjectTemplateType("array", "std::array", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeU16}, {Kind: "constant", Type: kir.TypeU64, Value: "4"}})
	var fs []any
	for _, x := range []struct {
		name, op, symbol string
		params           []kir.Value
		result           kir.Type
	}{
		{"Create", "constructor", "std::array", nil, owner},
		{"Size", "const-method", "size", []kir.Value{{Name: "self", Type: owner}}, kir.TypeU64},
		{"Empty", "const-method", "empty", []kir.Value{{Name: "self", Type: owner}}, kir.TypeBool},
	} {
		fs = append(fs, map[string]any{"name": x.name, "parameters": x.params, "result": x.result, "contract": kir.ForeignCPP{Header: "array", Symbol: x.symbol, ObjectOperation: x.op, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Standard array is stored inline in a noncopyable language owner; observer methods retain no references."}})
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "arrays", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	const source = `import cpp {Create,Size,Empty} from "arrays";type A=CppObject<"array","std::array",[uint16,CppValue<uint64,4>]>;function Transfer(v:A):A{return v;}function result():int64{const first=Create();const moved=Transfer(first);return Empty(moved)?0:int64(Size(moved))+38;}`
	data, err := generateCPPImport(t, source, sourcecompiler.Options{Emit: "kir", CPPBindings: path})
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
	if err != nil {
		t.Fatal(err)
	}
	checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	bad := `import cpp {Create,Size} from "arrays";function result():int64{const first=Create();const moved=first;return int64(Size(first));}`
	if out, err := generateCPPImport(t, bad, sourcecompiler.Options{Emit: "cpp", CPPBindings: path}); err == nil || len(out) != 0 {
		t.Fatal("copyable native type bypassed source move checks", err)
	}
}
