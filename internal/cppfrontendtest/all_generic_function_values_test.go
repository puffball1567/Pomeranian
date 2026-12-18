package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericFunctionValues(t *testing.T) {
	if !t.Run("Transport", testGenericFunctionValueTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericFunctionValueMatrix)
	ok = t.Run("Library", testGenericFunctionValueLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testGenericFunctionValueCompilerMemory)
	}
}

func testGenericFunctionValueTransport(t *testing.T) {
	m := standardTextModule(t, genericFunctionValueFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("generic reference transport changed", err)
	}
	refs := 0
	var walk func(kir.Expression)
	walk = func(e kir.Expression) {
		if e.Op == "function-ref" && len(e.TypeArguments) > 0 {
			refs++
		}
		for _, a := range e.Arguments {
			walk(a)
		}
	}
	for _, f := range m.Functions {
		for _, s := range f.Body {
			if s.Value != nil {
				walk(*s.Value)
			}
		}
	}
	if refs < 96 {
		t.Fatal("generic function references lost concrete arguments", refs)
	}
	if _, err = kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
	genericFunctionValueLibrary(t)
	testGenericFunctionValueRejections(t)
}

func testGenericFunctionValueMatrix(t *testing.T) {
	m := standardTextModule(t, genericFunctionValueFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		fields := append(append(append([]string{}, genericFunctionValueScalarFields...), "pair"), genericFunctionValueArrayFields...)
		fields = append(fields, "equal")
		if i < 8 {
			fields = append(fields, "sum", "zero")
		}
		for _, field := range fields {
			index, typ, ok := kir.RecordFieldInfo(fn.Result, field)
			if !ok {
				t.Fatal(field)
			}
			writer := "WriteValue"
			if _, _, ok := kir.ArrayInfo(typ); ok {
				writer = "WriteFixed"
			} else if _, ok := kir.DynamicArrayInfo(typ); ok {
				writer = "WriteValues"
			}
			fmt.Fprintf(&harness, "%s(v.F%d);", writer, index)
		}
		harness.WriteString("}")
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed, row.n)
		for i, f := range collectionFixtures() {
			head := f.values(row.seed)[0]
			values := f.values(row.seed)[:row.n]
			for range genericFunctionValueScalarFields {
				fmt.Fprint(&want, head.token, " ")
			}
			writeCollection(&want, []collectionValue{head, head})
			for _, items := range [][]collectionValue{values, values, values, nil} {
				writeCollection(&want, items)
			}
			fmt.Fprint(&want, boolDigit(head.value == head.value), " ")
			if i < 8 {
				fmt.Fprint(&want, genericIntegerSum(f, []collectionValue{head}, row.seed).token, " ", collectionToken(zeroCollectionInteger(f)).token, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs × 12 families: explicit/contextual/argument/returned/stored/coalesced generic references, fixed/dynamic arrays, empty factories, callbacks, constraints and complete values match handwritten Go")
}
