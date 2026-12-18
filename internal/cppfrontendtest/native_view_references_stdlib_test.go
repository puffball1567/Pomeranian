package cppfrontendtest

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCPPFrontendNativeViewReferencesStandardLibrary(t *testing.T) {
	nativeViewReferencePlan(t)
	view := kir.NativeObjectType("api.hpp", "std::string_view")
	var fs []any
	add := func(name, op, symbol, mode string, params []kir.Value, result kir.Type, passing []string, escape bool) {
		life := ""
		if mode != "" {
			life = "until-copy"
		}
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "api.hpp", Symbol: symbol, ObjectOperation: op, ParameterPassing: passing, ResultPassing: mode, ResultLifetime: life, Effects: "stateful", NoThrow: true, NoEscape: escape, Safety: "trusted", TrustReason: "Reviewed empty/default or globally backed view descriptors; backing storage remains unchanged while native view owners exist and assignment results are copied before clear."}})
	}
	add("EmptyView", "constructor", "std::string_view", "", nil, view, nil, true)
	add("MakeView", "factory", "view_refs::make_view", "", nil, view, nil, true)
	add("AssignView", "method", "operator=", "string-view-ref-copy", []kir.Value{{Name: "self", Type: view, Ownership: kir.OwnershipBorrowMut}, {Name: "input", Type: view, Ownership: kir.OwnershipBorrow}}, kir.TypeString, []string{"receiver", "const-ref"}, true)
	add("Store", "", "view_refs::store", "", []kir.Value{{Name: "input", Type: kir.TypeString}}, kir.TypeVoid, []string{"string-rvalue-ref"}, true)
	add("Clear", "", "view_refs::clear", "", nil, kir.TypeVoid, nil, false)
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "standard_view", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {EmptyView,MakeView,AssignView,Store,Clear} from "standard_view";function Work():[2]string{let receiver=EmptyView();const value=MakeView();const first=AssignView(receiver,value);receiver=EmptyView();const empty=EmptyView();const blank=AssignView(receiver,empty);return [first,blank];}function Evaluate(x:string):[3]string{Store(x);const values=Work();Clear();return [values[0],values[1],x];}function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: path})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing standard view evaluator")
	}
	driver := nativeStringValueCodecCPP + fmt.Sprintf(`static std::string copy_standard_view(std::string_view v){if(v.empty())return {};return std::string(v.data(),v.size());}static std::array<std::string,3> reference(const std::string& x){view_refs::store(std::string(x));std::array<std::string,3> out;{std::string_view receiver{},value=view_refs::make_view(),empty{};const auto first=copy_standard_view(receiver=value);receiver=std::string_view{};const auto blank=copy_standard_view(receiver=empty);out={first,blank,x};}view_refs::clear();return out;}int main(){std::string token;while(std::cin>>token){const auto x=input_text(token);const auto r=%s(x);if(r!=reference(x))return 1;for(const auto& v:r)output_text(v);std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nativeStringInputs() {
		token := "h" + hex.EncodeToString([]byte(p[0]))
		fmt.Fprintln(&input, token)
		fmt.Fprintln(&want, token, "h", token, "")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"}, "-I"+nativeViewReferenceDirectory)
}
