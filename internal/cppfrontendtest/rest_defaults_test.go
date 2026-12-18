package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendRestDefaults(t *testing.T) {
	if !t.Run("Transport", testRestDefaultsTransport) || !t.Run("Rejections", testRestDefaultsRejections) {
		return
	}
	ok := t.Run("Matrix", testRestDefaultsMatrix)
	ok = t.Run("Effects", testRestDefaultsEffects) && ok
	ok = t.Run("Modules", testRestDefaultsModules) && ok
	ok = t.Run("Library", testRestDefaultsLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testRestDefaultsCompilerMemory)
	}
}

func testRestDefaultsTransport(t *testing.T) {
	for _, source := range []string{restDefaultsSource(), restDefaultsEffectsSource} {
		m := floatingClassificationModule(t, source)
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
			t.Fatal("unstable default/rest transport", err)
		}
		if _, err = kir.EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
		for _, marker := range []string{"rest-array", "argument-spread", "array-spread", "checked-value"} {
			if bytes.Contains(data, []byte(marker)) {
				t.Fatal("private marker escaped into KIR", marker)
			}
		}
	}
	restDefaultsModuleCPP(t)
	restDefaultsLibrary(t)
	for i, c := range restDefaultsCompilerCases() {
		out, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid raw rejection scaffold", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid raw serialization scaffold", i, err, diag)
		}
	}
	t.Log("12 scalar/string families, default order/dependencies, source imports, library wrappers and raw compiler cases checked before native matrices")
}

func testRestDefaultsMatrix(t *testing.T) {
	m := floatingClassificationModule(t, restDefaultsSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness strings.Builder
	harness.WriteString(writer)
	harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for _, fixture := range collectionFixtures() {
		f := functions["RD"+fixture.name]
		fmt.Fprintf(&harness, "{const auto v=%s(seed,n);", f.Symbol)
		for _, field := range restDefaultsFields {
			index, _, ok := kir.RecordFieldInfo(f.Result, field)
			if !ok {
				t.Fatal(field)
			}
			fmt.Fprintf(&harness, "WriteValues(v.F%d);", index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, f := range collectionFixtures() {
			restDefaultsExpected(f, row.seed, row.n, &want)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 element families × ten complete arrays: omitted/partial/full defaults, ordered spreads, forwarding and original storage against handwritten Go")
}
