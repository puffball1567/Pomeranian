package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendModuleConstants(t *testing.T) {
	if !t.Run("Transport", testModuleExportTransport) || !t.Run("Rejections", testModuleExportRejections) {
		return
	}
	ok := t.Run("Matrix", testModuleExportMatrix)
	ok = t.Run("Library", testModuleExportLibrary) && ok
	ok = t.Run("Freestanding", testModuleExportFreestanding) && ok
	if ok {
		t.Run("CompilerMemory", testModuleExportCompilerMemory)
	}
}

func testModuleExportTransport(t *testing.T) {
	m := standardTextModule(t, moduleExportFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("constant import transport changed", err)
	}
	if len(m.Functions) != 9 {
		t.Fatalf("constants became runtime callables or diamond imports duplicated declarations: %d", len(m.Functions))
	}
	for _, f := range m.Functions {
		if f.Name == "I8" || strings.HasSuffix(f.Name, "_Width") || strings.HasSuffix(f.Name, "_Values") {
			t.Fatal("constant survived as callable", f.Name)
		}
	}
	if _, err = kir.EmitCPP(m); err != nil {
		t.Fatal(err)
	}
	moduleExportLibrary(t)
	moduleExportFreestandingCPP(t)
	for i, c := range moduleExportCompilerInputs(t) {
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

func testModuleExportMatrix(t *testing.T) {
	m := standardTextModule(t, moduleExportFiles(), "main.kirsrc", sourcecompiler.Options{})
	var target kir.Function
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			target = f
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString("#include <vector>\n#include <array>\n#include <bit>\n#include <type_traits>\n")
	harness.WriteString(writer)
	harness.WriteString("template<class T,std::size_t N>static void WriteFixed(const std::array<T,N>& values){std::cout<<N<<' ';for(const auto& value:values)WriteValue(value);}\n")
	fmt.Fprintf(&harness, "int main(){std::uint64_t seed;while(std::cin>>seed){const auto row=%s(seed);", target.Symbol)
	for _, field := range moduleExportFields {
		index, typ, ok := kir.RecordFieldInfo(target.Result, field)
		if !ok {
			t.Fatal(field)
		}
		fn := "WriteValue"
		if _, _, ok := kir.ArrayInfo(typ); ok {
			fn = "WriteFixed"
		}
		fmt.Fprintf(&harness, "%s(row.F%d);", fn, index)
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed)
		want.WriteString(moduleExportExpected(row.seed))
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 executed rows × 17 complete fields: exported/imported scalar widths, strings/records/arrays, derived values/type extents, defaults, diamond scopes, shadowing and independent copies match handwritten Go")
}
