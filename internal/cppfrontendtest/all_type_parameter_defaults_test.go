package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendTypeParameterDefaults(t *testing.T) {
	if !t.Run("Transport", testTypeParameterDefaultTransport) {
		return
	}
	ok := t.Run("Matrix", testTypeParameterDefaultMatrix)
	ok = t.Run("Library", testTypeParameterDefaultLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testTypeParameterDefaultMemory)
	}
}

func testTypeParameterDefaultTransport(t *testing.T) {
	m := standardTextModule(t, typeParameterDefaultFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable type-default transport", err)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	typeParameterDefaultLibrary(t)
	testTypeParameterDefaultRejections(t)
}

func testTypeParameterDefaultMatrix(t *testing.T) {
	m := standardTextModule(t, typeParameterDefaultFiles(), "main.kirsrc", sourcecompiler.Options{})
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
	harness.WriteString("template<class T,std::size_t N>static void WriteFixed(const std::array<T,N>& values){std::cout<<N<<' ';for(const auto& value:values)WriteValue(value);}\nint main(){std::uint64_t seed;std::uint32_t n;while(std::cin>>seed>>n){")
	for i, f := range collectionFixtures() {
		fn := functions["Ref"+f.name]
		fmt.Fprintf(&harness, "{const auto v=%s(seed,n);", fn.Symbol)
		fields := append([]string{"copied", "context", "pair"}, typeDefaultArrayFields...)
		fields = append(fields, "equal")
		if i < 8 {
			fields = append(fields, "sum")
		}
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
			fmt.Fprintf(&harness, "%s(v.F%d);", method, index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for i, f := range collectionFixtures() {
			head := f.values(row.seed)[0]
			values := f.values(row.seed)[:row.n]
			fmt.Fprint(&want, head.token, " ", head.token, " ")
			writeCollection(&want, []collectionValue{head, head})
			for _, field := range typeDefaultArrayFields {
				items := values
				switch field {
				case "empty", "optional", "rest0", "restspread":
					items = nil
				}
				writeCollection(&want, items)
			}
			fmt.Fprint(&want, boolDigit(head.value == head.value), " ")
			if i < 8 {
				fmt.Fprint(&want, genericIntegerSum(f, []collectionValue{head}, row.seed).token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 families: concrete/dependent/chained type defaults, partial explicit arguments, inference precedence, callbacks, rest/default/recursive calls and full arrays match handwritten Go")
}
