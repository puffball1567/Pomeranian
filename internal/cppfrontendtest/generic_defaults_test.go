package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"reflect"
	"strings"
	"testing"
)

func TestCPPFrontendGenericDefaults(t *testing.T) {
	if !t.Run("Transport", testGenericDefaultsTransport) || !t.Run("Rejections", testGenericDefaultsRejections) {
		return
	}
	ok := t.Run("Matrix", testGenericDefaultsMatrix)
	ok = t.Run("Effects", testGenericDefaultsEffects) && ok
	ok = t.Run("Modules", testGenericDefaultsModules) && ok
	ok = t.Run("Library", testGenericDefaultsLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testGenericDefaultsCompilerMemory)
	}
}

func testGenericDefaultsTransport(t *testing.T) {
	for _, source := range []string{genericDefaultsSource(), genericDefaultsEffectsSource} {
		m := floatingClassificationModule(t, source)
		functions := map[string]kir.Function{}
		for _, f := range m.Functions {
			functions[f.Name] = f
		}
		adapters := 0
		for _, f := range m.Functions {
			if !strings.HasPrefix(f.Name, "$default_GD") {
				continue
			}
			base := strings.TrimPrefix(f.Name, "$default_")
			base = base[:strings.LastIndex(base, "_")]
			target, found := functions[base]
			if !found || !reflect.DeepEqual(f.TypeParameters, target.TypeParameters) {
				t.Fatal("adapter lost generic names/constraints", f.Name)
			}
			adapters++
		}
		if adapters == 0 {
			t.Fatal("missing generic default adapters")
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
			t.Fatal("unstable generic-default transport", err)
		}
		if _, err = kir.EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
	}
	genericDefaultsModuleCPP(t)
	genericDefaultsLibrary(t)
	for i, c := range genericDefaultsCompilerCases() {
		out, diag, err := invoke(t, buildFrontend(t), c.source)
		if c.reject {
			if err == nil || len(out) != 0 || diag == "" {
				t.Fatal("invalid raw rejection scaffold", i, err, diag)
			}
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("invalid raw serialization scaffold", i, err, diag)
		}
	}
	t.Log("generic adapter parameters/constraints, transport, all raw cases and module/library emission checked before native execution")
}

func testGenericDefaultsMatrix(t *testing.T) {
	m := floatingClassificationModule(t, genericDefaultsSource())
	checkGenericDefaultsMatrix(t, m)
}

func checkGenericDefaultsMatrix(t *testing.T, m kir.Module) {
	t.Helper()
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
	for i, fixture := range collectionFixtures() {
		f := functions["GD"+fixture.name]
		fmt.Fprintf(&harness, "{const auto v=%s(seed,n);", f.Symbol)
		fields := append(append([]string(nil), genericDefaultsFields...), "equal", "different", "count")
		if i < 8 {
			fields = append(fields, "sum", "zero")
		}
		for j, field := range fields {
			index, _, ok := kir.RecordFieldInfo(f.Result, field)
			if !ok {
				t.Fatal(field)
			}
			writer := "WriteValue"
			if j < len(genericDefaultsFields) {
				writer = "WriteValues"
			}
			fmt.Fprintf(&harness, "%s(v.F%d);", writer, index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	var input, want strings.Builder
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, f := range collectionFixtures() {
			genericDefaultsExpected(f, row.seed, row.n, &want)
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 families: twelve complete arrays, equality/counts, eight-width integer wrapping and signed/unsigned constraint forwarding; handwritten Go references")
}
