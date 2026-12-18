package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTextValueMethods(t *testing.T) {
	buildFrontend(t)
	if !t.Run("Inputs", testTextValueInputs) {
		return
	}
	if !t.Run("Matrix", testTextValueMatrix) {
		return
	}
	if !t.Run("Effects", testTextValueEffects) {
		return
	}
	if !t.Run("Library", testTextValueLibrary) {
		return
	}
	t.Run("Example", testTextValueExample)
	t.Run("RelatedInputs", testCollectionMethodInputs)
	t.Run("CompilerMemory", func(t *testing.T) {
		inputs := textValueCompilerInputs(t)
		checkFrontendModuleMemoryCases(t, inputs)
		t.Logf("%d text value-method graphs", len(inputs))
	})
}

func testTextValueMatrix(t *testing.T) {
	checkTextMethodMatrix(t, textValueMethodFiles(), textValueFields, standardTextInputs(), textValueExpected)
	t.Log("384 input/separator/limit rows × 15 full fields × two implementations match handwritten Go; direct methods and standard module results agree")
}

func checkTextMethodMatrix(t *testing.T, files map[string]string, fields []string, rows []standardTextInput, expected func(standardTextInput) string) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable text method transport", err)
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h strings.Builder
	h.WriteString(writer)
	h.WriteString(`static unsigned Digit(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
static std::string ReadHex(const std::string& token){std::string out;for(std::size_t i=1;i+1<token.size();i+=2)out.push_back(static_cast<char>(Digit(token[i])*16+Digit(token[i+1])));return out;}
int main(){std::string a,b;std::int64_t limit;while(std::cin>>a>>b>>limit){`)
	for _, name := range []string{"TextCase", "ReferenceCase"} {
		f, ok := functions[name]
		if !ok {
			t.Fatal(name)
		}
		fmt.Fprintf(&h, "{const auto row=%s(ReadHex(a),ReadHex(b),limit);", f.Symbol)
		for _, field := range fields {
			index, _, ok := kir.RecordFieldInfo(f.Result, field)
			if !ok {
				t.Fatal(field)
			}
			writer := "WriteValue"
			if field == "parts" || field == "limited" {
				writer = "WriteValues"
			}
			fmt.Fprintf(&h, "%s(row.F%d);", writer, index)
		}
		h.WriteString("}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	var input, want strings.Builder
	for _, row := range rows {
		fmt.Fprintln(&input, collectionToken(row.value).token, collectionToken(row.separator).token, row.limit)
		result := expected(row)
		want.WriteString(result)
		want.WriteString(result)
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
}
