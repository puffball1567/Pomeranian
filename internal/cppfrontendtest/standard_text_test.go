package cppfrontendtest

import (
	"bytes"
	"context"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"path/filepath"
	"strings"
	"testing"
)

func standardTextModule(t *testing.T, files map[string]string, entry string, options sourcecompiler.Options) kir.Module {
	t.Helper()
	dir := writeSourceModules(t, files)
	options.Frontend = buildFrontend(t)
	options.SourceFile = filepath.Join(dir, entry)
	options.Emit = "kir"
	data, err := sourcecompiler.Generate(context.Background(), options, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestCPPFrontendStandardText(t *testing.T) {
	if !t.Run("Transport", testStandardTextTransport) || !t.Run("Rejections", testStandardTextRejections) {
		return
	}
	ok := t.Run("Matrix", testStandardTextMatrix)
	ok = t.Run("Composition", testStandardTextComposition) && ok
	ok = t.Run("Library", testStandardTextLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testStandardTextCompilerMemory)
	}
}

func testStandardTextTransport(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": standardTextSource}, "main.kirsrc", sourcecompiler.Options{})
	counts := map[string]int{}
	for _, f := range m.Functions {
		if strings.HasPrefix(f.Name, "$stdlib_text_") {
			counts[f.Name]++
		}
	}
	for _, name := range []string{
		"isEmpty", "isBlankAscii", "trimAscii", "trimAsciiStart", "trimAsciiEnd",
		"stripPrefix", "stripSuffix", "cut", "cutLast", "split", "splitN",
	} {
		if counts["$stdlib_text_"+name] != 1 {
			t.Fatal("missing or duplicate standard text declaration", name)
		}
	}
	for name, n := range counts {
		if n != 1 {
			t.Fatal("standard module alias caused duplicate loading", name)
		}
	}
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("unstable standard text transport", err)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	standardTextCompositionCPP(t)
	standardTextLibrary(t)
	for i, c := range standardTextCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid rejection scaffold", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid valid scaffold", i, err, diag)
		}
	}
}

func testStandardTextMatrix(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": standardTextSource}, "main.kirsrc", sourcecompiler.Options{})
	var target kir.Function
	for _, f := range m.Functions {
		if f.Name == "TextCase" {
			target = f
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString(`
static unsigned Digit(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
static std::string ReadHex(const std::string& token){std::string out;for(std::size_t i=1;i+1<token.size();i+=2)out.push_back(static_cast<char>(Digit(token[i])*16+Digit(token[i+1])));return out;}
int main(){std::string a,b;std::int64_t limit;while(std::cin>>a>>b>>limit){`)
	fmt.Fprintf(&harness, "const auto row=%s(ReadHex(a),ReadHex(b),limit);", target.Symbol)
	for _, field := range standardTextFields {
		index, _, ok := kir.RecordFieldInfo(target.Result, field)
		if !ok {
			t.Fatal(field)
		}
		fn := "WriteValue"
		if field == "parts" || field == "limited" {
			fn = "WriteValues"
		}
		fmt.Fprintf(&harness, "%s(row.F%d);", fn, index)
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range standardTextInputs() {
		fmt.Fprintln(&input, collectionToken(row.value).token, collectionToken(row.separator).token, row.limit)
		want.WriteString(standardTextExpected(row))
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("384 input/separator/limit rows × 16 full result fields covering all 11 exports; byte-exact handwritten Go comparisons")
}
