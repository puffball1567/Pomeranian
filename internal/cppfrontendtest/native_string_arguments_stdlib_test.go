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

func TestCPPFrontendNativeStringArgumentsStandardLibrary(t *testing.T) {
	owner := kir.NativeObjectTemplateType("optional", "std::optional", []kir.ForeignTemplateArgument{{Kind: "type", Type: kir.TypeString}})
	var fs []any
	add := func(name, op, symbol, q, mode string, params []kir.Value, result kir.Type, passing []string) {
		life, _ := kir.NativeReferenceResultLifetime(mode)
		fs = append(fs, map[string]any{"name": name, "parameters": params, "result": result, "contract": kir.ForeignCPP{Header: "optional", Symbol: symbol, ObjectOperation: op, ReceiverQualifier: q, ResultPassing: mode, ResultLifetime: life, ParameterPassing: passing, Effects: "stateful", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed engaged optional string snapshots copy before reset/destruction, with no retained views or owner references."}})
	}
	add("Create", "constructor", "std::optional", "", "", []kir.Value{{Name: "value", Type: kir.TypeString}}, owner, []string{"string-rvalue-ref"})
	for i, mode := range []string{"const-ref-copy", "ref-copy", "rvalue-ref-copy", "const-rvalue-ref-copy"} {
		add([]string{"ReadText", "PeekText", "TakeText", "InspectText"}[i], []string{"const-method", "method", "method", "const-method"}[i], "operator*", []string{"&", "&", "&&", "&&"}[i], mode, []kir.Value{{Name: "self", Type: owner}}, kir.TypeString, nil)
	}
	add("Clear", "method", "reset", "", "", []kir.Value{{Name: "self", Type: owner}}, kir.TypeVoid, nil)
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "optional", "functions": fs}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {Create,ReadText,PeekText,TakeText,InspectText,Clear} from "optional";function Evaluate(x:string,y:string):[4]string{let a=Create(x);const first=ReadText(a);const second=PeekText(a);Clear(a);const b=Create(y);const third=TakeText(b);const c=Create(x+y);const fourth=InspectText(c);return [first,second,third,fourth];}function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: path})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing optional string evaluator")
	}
	driver := nativeStringValueCodecCPP + fmt.Sprintf(`static std::array<std::string,4> reference(const std::string& x,const std::string& y){std::optional<std::string> a(x),b(y),c(x+y);const auto first=*std::as_const(a);const auto second=*a;a.reset();const auto third=std::string(static_cast<const std::string&>(*std::move(b)));const auto fourth=std::string(*std::move(std::as_const(c)));return {first,second,third,fourth};}
int main(){std::string tx,ty;while(std::cin>>tx>>ty){const auto x=input_text(tx),y=input_text(ty);const auto r=%s(x,y);if(r!=reference(x,y))return 1;for(const auto& v:r)output_text(v);std::cout<<'\n';}}`, symbol)
	var input, want strings.Builder
	for _, p := range nativeStringInputs() {
		x, y := p[0], p[1]
		fmt.Fprintln(&input, "h"+hex.EncodeToString([]byte(x)), "h"+hex.EncodeToString([]byte(y)))
		for _, v := range []string{x, x, y, x + y} {
			fmt.Fprint(&want, "h", hex.EncodeToString([]byte(v)), " ")
		}
		fmt.Fprintln(&want)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
