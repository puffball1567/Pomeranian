package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendModuleReexports(t *testing.T) {
	if !t.Run("Transport", testModuleReexportTransport) || !t.Run("Rejections", testModuleReexportRejections) {
		return
	}
	ok := t.Run("Matrix", testModuleReexportMatrix)
	ok = t.Run("Library", testModuleReexportLibrary) && ok
	ok = t.Run("Freestanding", testModuleReexportFreestanding) && ok
	if ok {
		t.Run("CompilerMemory", testModuleReexportCompilerMemory)
	}
}

func testModuleReexportTransport(t *testing.T) {
	m := standardTextModule(t, moduleReexportFiles(), "main.kirsrc", sourcecompiler.Options{})
	checkModuleReexportTransport(t, m)
	moduleReexportLibrary(t)
	moduleReexportFreestandingCPP(t)
	for i, c := range moduleReexportCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid rejection fixture", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid valid fixture", i, err, diag)
		}
	}
}

func checkModuleReexportTransport(t *testing.T, m kir.Module) {
	t.Helper()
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
		t.Fatal("re-export transport changed", err)
	}
	counts := map[string]int{}
	for _, f := range m.Functions {
		counts[f.Name]++
	}
	for _, suffix := range []string{"_Double", "_Left", "_Right", "_clamp", "_join"} {
		count := 0
		for name, n := range counts {
			if strings.HasSuffix(name, suffix) {
				count += n
			}
		}
		if count != 1 {
			t.Fatal("re-export synthesized or duplicated a definition", suffix, count)
		}
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}

func testModuleReexportMatrix(t *testing.T) {
	checkModuleReexportMatrix(t, moduleReexportFiles())
}

type moduleExportObservation struct {
	name     string
	expected func(uint64) any
}

func checkModuleReexportMatrix(t *testing.T, files map[string]string, extra ...moduleExportObservation) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	var target kir.Function
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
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
	fmt.Fprintf(&harness, "WriteValue(%s(seed));WriteValue(%s(std::bit_cast<std::int64_t>(seed)));WriteValue(%s(std::bit_cast<std::int64_t>(seed)));", symbols["ModuleText"], symbols["Forward"], symbols["Bounded"])
	for _, observation := range extra {
		if symbols[observation.name] == "" {
			t.Fatal("missing observation function", observation.name)
		}
		fmt.Fprintf(&harness, "WriteValue(%s(seed));", symbols[observation.name])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed)
		want.WriteString(strings.TrimSuffix(moduleExportExpected(row.seed), "\n"))
		for _, value := range []any{fmt.Sprint(row.seed) + "|" + exportConstantText, int64(row.seed) * 3, moduleReexportClamp(int64(row.seed))} {
			fmt.Fprint(&want, collectionToken(value).token, " ")
		}
		for _, observation := range extra {
			fmt.Fprint(&want, collectionToken(observation.expected(row.seed)).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("96 executed rows × %d complete fields match handwritten Go through aliased module imports/exports, defaults, callbacks and standard modules", 20+len(extra))
}
