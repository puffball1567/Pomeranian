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

func TestCPPFrontendNativeStringArraysStandardLibrary(t *testing.T) {
	typ := kir.ArrayType(2, kir.TypeString)
	var functions []any
	for _, fn := range []struct{ name, symbol string }{{"Move", "std::move"}, {"Forward", "std::forward"}} {
		functions = append(functions, map[string]any{"name": fn.name, "parameters": []kir.Value{{Name: "input", Type: typ}}, "result": typ, "contract": kir.ForeignCPP{Header: "utility", Symbol: fn.symbol, ParameterPassing: []string{"rvalue-ref"}, ResultPassing: "rvalue-ref-copy", ResultLifetime: "until-copy", TemplateSpecialization: []kir.ForeignTemplateArgument{{Kind: "type", Type: typ}}, Effects: "pure", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed actual standard-library references to independent owning string-array snapshots, copied before local destruction."}})
	}
	data, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "utility", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Move,Forward} from "utility";function Evaluate(x:string,y:string):[3][2]string{const input:[2]string=[x,y];return [Move(input),Forward(input),input];}function result():int64{return 42;}`
	module := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: path})
	cpp, err := kir.EmitCPP(module)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, fn := range module.Functions {
		if fn.Name == "Evaluate" {
			symbol = fn.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing evaluator")
	}
	driver := nativeStringValueCodecCPP + fmt.Sprintf(`int main(){std::string tx,ty;while(std::cin>>tx>>ty){const std::array<std::string,2> input{input_text(tx),input_text(ty)};auto a=input,b=input;const auto& moved=std::move(a);const auto& forwarded=std::forward<std::array<std::string,2>>(std::move(b));const std::array<std::array<std::string,2>,3> expected{moved,forwarded,input};const auto result=%s(input.at(0),input.at(1));if(result!=expected)return 1;for(const auto& row:result)for(const auto& text:row)output_text(text);std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, pair := range nativeStringInputs() {
		x, y := "h"+hex.EncodeToString([]byte(pair[0])), "h"+hex.EncodeToString([]byte(pair[1]))
		fmt.Fprintln(&input, x, y)
		fmt.Fprintln(&want, x, y, x, y, x, y, "")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
