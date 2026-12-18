package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicValues(t *testing.T) {
	if !t.Run("Transport", testDynamicValuesTransport) {
		return
	}
	if !t.Run("Rejections", testDynamicValuesRejections) {
		return
	}
	if !t.Run("Modules", testDynamicValuesModules) {
		return
	}
	ok := t.Run("Differential", testDynamicValuesDifferential)
	ok = t.Run("Effects", testDynamicValuesEffects) && ok
	ok = t.Run("Library", testDynamicValuesLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testDynamicValuesCompilerMemory)
	}
}

func testDynamicValuesTransport(t *testing.T) {
	for _, source := range []string{dynamicValuesSource(), dynamicValuesEffectsSource} {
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
	data, diagnostic, err := invokeLibrary(t, buildFrontend(t), dynamicValuesLibrarySource)
	if err != nil || diagnostic != "" {
		t.Fatal(err, diagnostic)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "values_api"); err != nil {
		t.Fatal(err)
	}
}

func testDynamicValuesDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicValuesSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbols := map[string]string{}
	for _, f := range m.Functions {
		symbols[f.Name] = f.Symbol
	}
	var harness strings.Builder
	harness.WriteString(dynamicFlatMapWriterCPP)
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto left=%s(seed,n);const auto right=%s(seed^159,5-n);const auto value=%s(seed,missing);", symbols["Make"+f.name], symbols["Make"+f.name], symbols["Needle"+f.name])
		fmt.Fprintf(&harness, "WriteValues(%s<%s>(missing,left,right));WriteValues(%s<%s>(missing,left,right));WriteValues(%s<%s>(missing,left,right,value));WriteValues(%s(missing,seed,n));WriteValues(%s(left));WriteValues(left);WriteValues(right);", symbols["Choose"], f.cpp, symbols["NestedChoice"], f.cpp, symbols["ChangedChoice"], f.cpp, symbols["Fresh"+f.name], symbols["ConditionalChunk"+f.name])
		if f.name != "float32" && f.name != "float64" {
			fmt.Fprintf(&harness, "WriteValues(%s(left));WriteValues(%s(missing,left,right));WriteValues(%s(missing,left,right));", symbols["Default"+f.name], symbols["SortChoice"+f.name], symbols["ChoiceSort"+f.name])
		}
		harness.WriteString("}\n")
	}
	fmt.Fprintf(&harness, "WriteValues(%s(missing));std::cout<<'\\n';}}\n", symbols["ContextualChoice"])
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := genericLoopInputs()
	for _, row := range rows {
		flag := 0
		if row.missing {
			flag = 1
		}
		fmt.Fprintln(&input, row.seed, row.n, flag)
		want.WriteString(dynamicValuesExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct input tuples × 12 element families: seven arrays per family, three additional default-sort arrays for ten totally ordered families, plus contextual empty/string selection", len(rows))
}
