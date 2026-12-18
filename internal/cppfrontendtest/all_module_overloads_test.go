package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendModuleOverloads(t *testing.T) {
	if !t.Run("Transport", testModuleOverloadTransport) {
		return
	}
	ok := true
	for _, direct := range []bool{true, false} {
		ok = t.Run(fmt.Sprintf("MatrixDirect%t", direct), func(t *testing.T) { checkModuleOverloadMatrix(t, direct) }) && ok
	}
	ok = t.Run("Library", testModuleOverloadLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testModuleOverloadCompilerMemory)
	}
}

func testModuleOverloadTransport(t *testing.T) {
	for _, direct := range []bool{true, false} {
		m := standardTextModule(t, moduleOverloadFiles(direct), "main.kirsrc", sourcecompiler.Options{})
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
			t.Fatal("unstable overload transport", err)
		}
		count := 0
		for _, f := range m.Functions {
			if strings.HasPrefix(f.Name, "$overload_") {
				count++
			}
		}
		if count != 34 || len(m.Exports) != 0 {
			t.Fatal("source overload aliases duplicated targets or created native exports", count, m.Exports)
		}
		if _, err = kir.EmitCPP(decoded); err != nil {
			t.Fatal(err)
		}
	}
	moduleOverloadLibrary(t)
	testModuleOverloadRejections(t)
}

func checkModuleOverloadMatrix(t *testing.T, direct bool) {
	checkModuleOverloadFilesMatrix(t, moduleOverloadFiles(direct))
}

func checkModuleOverloadFilesMatrix(t *testing.T, files map[string]string) {
	t.Helper()
	m := standardTextModule(t, files, "main.kirsrc", sourcecompiler.Options{})
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var harness, input, want strings.Builder
	harness.WriteString(writer)
	harness.WriteString("template<class T,std::size_t N>static void WriteFixed(const std::array<T,N>& a){std::cout<<N<<' ';for(const auto& v:a)WriteValue(v);}\nint main(){std::uint64_t seed;while(std::cin>>seed){")
	fmt.Fprintf(&harness, "WriteValue(%s(std::bit_cast<std::int64_t>(seed)));WriteValue(%s(seed));WriteValue(%s(seed));", functions["Evaluate"].Symbol, functions["RootNumber"].Symbol, functions["RootText"].Symbol)
	for _, f := range collectionFixtures() {
		fn := functions["Round"+f.name]
		fmt.Fprintf(&harness, "{const auto r=%s(seed);", fn.Symbol)
		for _, field := range []string{"direct", "reference"} {
			index, _, ok := kir.RecordFieldInfo(fn.Result, field)
			if !ok {
				t.Fatal(field)
			}
			fmt.Fprintf(&harness, "WriteValue(r.F%d);", index)
		}
		harness.WriteString("}")
	}
	fn := functions["Shapes"]
	fmt.Fprintf(&harness, "{const auto r=%s(seed);", fn.Symbol)
	for _, field := range []string{"original", "copy", "row", "changed"} {
		index, typ, ok := kir.RecordFieldInfo(fn.Result, field)
		if !ok {
			t.Fatal(field)
		}
		if _, _, array := kir.ArrayInfo(typ); array {
			fmt.Fprintf(&harness, "WriteFixed(r.F%d);", index)
		} else {
			for _, part := range []string{"code", "text"} {
				sub, _, ok := kir.RecordFieldInfo(typ, part)
				if !ok {
					t.Fatal(part)
				}
				fmt.Fprintf(&harness, "WriteValue(r.F%d.F%d);", index, sub)
			}
		}
	}
	harness.WriteString("}std::cout<<'\\n';}}\n")
	for _, row := range mapSnapshotInputs() {
		fmt.Fprintln(&input, row.seed)
		for _, value := range []any{functionOverloadOracle(int64(row.seed)), int64(row.seed) + 1, fmt.Sprint(row.seed) + "\x00🐱!"} {
			fmt.Fprint(&want, collectionToken(value).token, " ")
		}
		for _, f := range collectionFixtures() {
			value := f.values(row.seed)[0]
			fmt.Fprint(&want, value.token, " ", value.token, " ")
		}
		word := fmt.Sprint(row.seed) + "\x00🐱"
		for _, a := range [][]string{{word, "owned-012345678901234567890"}, {"changed", "owned-012345678901234567890"}} {
			fmt.Fprint(&want, "2 ")
			for _, s := range a {
				fmt.Fprint(&want, collectionToken(s).token, " ")
			}
		}
		for _, s := range []string{word, "changed"} {
			fmt.Fprint(&want, collectionToken(int64(row.seed)).token, " ", collectionToken(s).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(harness.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("96 inputs: complete scalar/callback results for 12 types, two complete fixed string arrays and two complete string-bearing records, plus overload/default/context behavior; handwritten Go references")
}
