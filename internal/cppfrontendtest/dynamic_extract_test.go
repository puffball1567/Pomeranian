package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicExtract(t *testing.T) {
	if !t.Run("Transport", testDynamicExtractTransport) || !t.Run("Rejections", testDynamicExtractRejections) || !t.Run("Modules", testDynamicExtractModules) {
		return
	}
	ok := t.Run("Differential", testDynamicExtractDifferential)
	ok = t.Run("Effects", testDynamicExtractEffects) && ok
	ok = t.Run("Library", testDynamicExtractLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testDynamicExtractCompilerMemory)
	}
}

func testDynamicExtractTransport(t *testing.T) {
	for _, source := range []string{dynamicExtractSource(), dynamicExtractEffectsSource} {
		m := floatingClassificationModule(t, source)
		data, _, err := kir.Encode(m)
		if err != nil {
			t.Fatal(err)
		}
		m, err = kir.Decode(data)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = kir.EmitCPP(m); err != nil {
			t.Fatal(err)
		}
	}
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicExtractLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "extract_api"); err != nil {
		t.Fatal(err)
	}
}

func testDynamicExtractDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicExtractSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var harness strings.Builder
	writer, _, found := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	if !found {
		t.Fatal("missing collection writer fixture")
	}
	harness.WriteString(writer)
	// Resolve field positions from the actual structural type, independently
	// of source declaration order or the emitter's private field layout.
	for _, f := range collectionFixtures() {
		var result kir.Type
		for _, fn := range m.Functions {
			if fn.Name == "Pop"+f.name {
				result = fn.Result
			}
		}
		okField, _, ok := kir.RecordFieldInfo(result, "ok")
		if !ok {
			t.Fatal("missing extraction result")
		}
		valueField, _, _ := kir.RecordFieldInfo(result, "value")
		restField, _, _ := kir.RecordFieldInfo(result, "rest")
		fmt.Fprintf(&harness, "template<typename R> static void Write%s(const R& item){std::cout<<item.F%d<<' ';WriteValue(item.F%d);WriteValues(item.F%d);}\n", f.name, okField, valueField, restField)
	}
	harness.WriteString("int main(){std::uint64_t seed,index;std::uint32_t n;while(std::cin>>seed>>n>>index){\n")
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto xs=%s(seed,n);Write%s(%s(xs));Write%s(%s(xs));", symbols["Make"+f.name], f.name, symbols["Pop"+f.name], f.name, symbols["Shift"+f.name])
		for _, index := range extractIndexTypes {
			fmt.Fprintf(&harness, "Write%s(%s(xs,index));", f.name, symbols["Remove"+f.name+index])
		}
		fmt.Fprintf(&harness, "WriteValues(%s<%s>(xs));WriteValues(%s<%s>(xs));WriteValues(%s<%s>(xs,std::bit_cast<std::int64_t>(index)));WriteValues(%s<%s>(xs,%s(seed,true)));WriteValues(xs);}\n", symbols["PopRest"], f.cpp, symbols["ShiftRest"], f.cpp, symbols["RemoveRest"], f.cpp, symbols["RestChanged"], f.cpp, symbols["Needle"+f.name])
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := extractInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row.seed, row.n, row.index)
		want.WriteString(dynamicExtractExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct seed/length/index tuples × 12 families: pop/shift plus eight index widths, all flags/values/remainders; five additional full arrays for generic composition and source independence", len(rows))
}
