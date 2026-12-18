package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendRecordComposition(t *testing.T) {
	if !t.Run("Transport", testRecordCompositionTransport) {
		return
	}
	ok := t.Run("Matrix", testRecordCompositionMatrix)
	ok = t.Run("Library", testRecordCompositionLibrary) && ok
	ok = t.Run("Freestanding", testRecordCompositionFreestanding) && ok
	if ok {
		t.Run("CompilerMemory", testRecordCompositionCompilerMemory)
	}
}

func testRecordCompositionTransport(t *testing.T) {
	m := standardTextModule(t, recordCompositionFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable record composition transport", err)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	recordCompositionLibrary(t)
	recordCompositionFreestandingCPP(t)
	testRecordCompositionRejections(t)
}

func testRecordCompositionMatrix(t *testing.T) {
	m := standardTextModule(t, recordCompositionFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness, input, want strings.Builder
	harness.WriteString(writer)
	harness.WriteString("template<class T,std::size_t N>static void WriteFixed(const std::array<T,N>& values){std::cout<<N<<' ';for(const auto& value:values)WriteValue(value);}\nint main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){const bool flag=(seed&1)!=0;")
	for _, f := range collectionFixtures() {
		fn := functions["Ref"+f.name]
		fmt.Fprintf(&harness, "{const auto value=%s(seed,n,flag);", fn.Symbol)
		fields := append(append(append([]string{}, recordCompositionScalarFields...), recordCompositionFixedFields...), recordCompositionArrayFields...)
		fields = append(fields, "equal")
		for _, field := range fields {
			index, typ, ok := kir.RecordFieldInfo(fn.Result, field)
			if !ok {
				t.Fatal(field)
			}
			method := "WriteValue"
			if _, _, ok := kir.ArrayInfo(typ); ok {
				method = "WriteFixed"
			} else if _, ok := kir.DynamicArrayInfo(typ); ok {
				method = "WriteValues"
			}
			fmt.Fprintf(&harness, "%s(value.F%d);", method, index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for _, f := range collectionFixtures() {
			values := f.values(row.seed)
			head, zero, tail := values[0], values[1], values[4]
			dispatched := zero
			if row.seed&1 != 0 {
				dispatched = head
			}
			for _, v := range []collectionValue{head, tail, dispatched, zero, dispatched, dispatched} {
				fmt.Fprint(&want, v.token, " ")
			}
			writeCollection(&want, []collectionValue{head, head})
			writeCollection(&want, []collectionValue{tail, head})
			items := values[:row.n]
			changed := append([]collectionValue{}, items...)
			if len(changed) > 0 {
				changed[0] = tail
			}
			writeCollection(&want, items)
			writeCollection(&want, changed)
			fmt.Fprint(&want, boolDigit(head.value == head.value), " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 families: inherited/intersected fields and real callback dispatch, independent scalar/fixed/dynamic-array copies, generic copies, nested views and complete values match handwritten Go")
}
