package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericRecords(t *testing.T) {
	if !t.Run("Transport", testGenericRecordTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericRecordMatrix)
	ok = t.Run("Effects", testGenericRecordEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericRecordMemory)
	}
}

func testGenericRecordTransport(t *testing.T) {
	m := standardTextModule(t, genericRecordFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable generic record transport", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}

func testGenericRecordMatrix(t *testing.T) {
	m := standardTextModule(t, genericRecordFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "template <typename T> static void WriteValues")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y;while(std::cin>>x>>y){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		for _, field := range []string{"values", "flags"} {
			slot, _, ok := kir.RecordFieldInfo(fn.Result, field)
			if !ok {
				t.Fatal("missing matrix result field", field)
			}
			if field == "values" {
				fmt.Fprintf(&h, "{const auto r=%s(x,y);", fn.Symbol)
			}
			fmt.Fprintf(&h, "for(auto v:r.F%d)WriteValue(v);", slot)
		}
		h.WriteString("}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	rows := genericUpdateInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		for _, f := range collectionFixtures() {
			want.WriteString(genericRecordExpected(f, row[0], row[1]))
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve value types: sixteen full values and four equality flags per type match handwritten Go, including exact floating payload/sign bits and owning byte strings", len(rows))
}
