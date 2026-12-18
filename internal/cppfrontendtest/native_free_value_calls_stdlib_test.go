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

func TestCPPFrontendNativeFreeValueCallsStandardLibrary(t *testing.T) {
	var functions []any
	for _, shape := range []struct {
		name string
		typ  kir.Type
		mode string
	}{{"Scalar", kir.TypeU64, "rvalue-ref"}, {"Array", kir.ArrayType(3, kir.TypeU64), "rvalue-ref"}, {"Text", kir.TypeString, "string-rvalue-ref"}} {
		for _, fn := range []struct{ name, symbol string }{{"Move", "std::move"}, {"Forward", "std::forward"}} {
			functions = append(functions, map[string]any{"name": fn.name + shape.name, "parameters": []kir.Value{{Name: "input", Type: shape.typ}}, "result": shape.typ, "contract": kir.ForeignCPP{Header: "utility", Symbol: fn.symbol, ParameterPassing: []string{shape.mode}, ResultPassing: "rvalue-ref-copy", ResultLifetime: "until-copy", TemplateSpecialization: []kir.ForeignTemplateArgument{{Kind: "type", Type: shape.typ}}, Effects: "pure", NoThrow: true, NoEscape: true, Safety: "trusted", TrustReason: "Reviewed actual move/forward references to wrapper snapshots copied before local storage is destroyed."}})
		}
	}
	b, err := json.Marshal(map[string]any{"version": 1, "libraries": []any{map[string]any{"name": "utility", "functions": functions}}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "bindings.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	source := `import cpp {MoveScalar,ForwardScalar,MoveArray,ForwardArray,MoveText,ForwardText} from "utility";function Evaluate(x:uint64,y:uint64,text:string):{words:[12]uint64,texts:[3]string}{const input:[3]uint64=[x,y,x+y];const sm=MoveScalar(x),sf=ForwardScalar(x);const am=MoveArray(input),af=ForwardArray(input);const tm=MoveText(text),tf=ForwardText(text);return {words:[sm,sf,am[0],am[1],am[2],af[0],af[1],af[2],x,input[0],input[1],input[2]],texts:[tm,tf,text]};}function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: path})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var f kir.Function
	for _, fn := range m.Functions {
		if fn.Name == "Evaluate" {
			f = fn
		}
	}
	if f.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	driver := nativeStringValueCodecCPP + fmt.Sprintf(`static std::array<std::uint64_t,12> reference(std::uint64_t x,std::uint64_t y){const std::array<std::uint64_t,3> input{x,y,x+y};auto smInput=x,sfInput=x;auto amInput=input,afInput=input;const auto sm=std::move(smInput),sf=std::forward<std::uint64_t>(std::move(sfInput));const auto am=std::move(amInput),af=std::forward<std::array<std::uint64_t,3>>(std::move(afInput));return {sm,sf,am[0],am[1],am[2],af[0],af[1],af[2],x,input[0],input[1],input[2]};}int main(){std::uint64_t x,y;std::string token;while(std::cin>>x>>y>>token){const auto text=input_text(token);const auto r=%s(x,y,text);const auto& words=r.%s;const auto& texts=r.%s;auto aInput=text,bInput=text;const auto a=std::move(aInput),b=std::forward<std::string>(std::move(bInput));if(words!=reference(x,y)||texts!=std::array<std::string,3>{a,b,text})return 1;for(auto n:words)std::cout<<n<<' ';for(const auto& v:texts)output_text(v);std::cout<<'\n';}}`, f.Symbol, collectionResultSlot(t, f.Result, "words"), collectionResultSlot(t, f.Result, "texts"))
	var input, want strings.Builder
	texts := nativeStringInputs()
	for i, p := range snapshotArgumentInputs() {
		x, y := p[0], p[1]
		text := texts[i][0]
		token := "h" + hex.EncodeToString([]byte(text))
		fmt.Fprintln(&input, x, y, token)
		for _, n := range []uint64{x, x, x, y, x + y, x, y, x + y, x, x, y, x + y} {
			fmt.Fprint(&want, n, " ")
		}
		fmt.Fprintln(&want, token, token, token, "")
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan-O0", "asan", "lsan", "valgrind-O0", "valgrind"})
}
