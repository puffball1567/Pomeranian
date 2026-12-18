package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendDynamicSplice(t *testing.T) {
	if !t.Run("Transport", testDynamicSpliceTransport) || !t.Run("Rejections", testDynamicSpliceRejections) || !t.Run("Modules", testDynamicSpliceModules) {
		return
	}
	ok := t.Run("Differential", testDynamicSpliceDifferential)
	ok = t.Run("Effects", testDynamicSpliceEffects) && ok
	ok = t.Run("Library", testDynamicSpliceLibrary) && ok
	if ok {
		t.Run("CompilerMemory", testDynamicSpliceCompilerMemory)
	}
}

func testDynamicSpliceTransport(t *testing.T) {
	for _, source := range []string{dynamicSpliceSource(), dynamicSpliceEffectsSource} {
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
	data, diag, err := invokeLibrary(t, buildFrontend(t), dynamicSpliceLibrarySource)
	if err != nil || diag != "" {
		t.Fatal(err, diag)
	}
	m, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = kir.EmitLibrary(m, kir.BackendCPP, "splice_api"); err != nil {
		t.Fatal(err)
	}
}

func testDynamicSpliceDifferential(t *testing.T) {
	m := floatingClassificationModule(t, dynamicSpliceSource())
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
		t.Fatal("missing writer")
	}
	harness.WriteString(writer)
	harness.WriteString("int main(){std::uint64_t seed;std::uint32_t n;std::int64_t start,count;while(std::cin>>seed>>n>>start>>count){\n")
	for _, f := range collectionFixtures() {
		fmt.Fprintf(&harness, "{const auto xs=%s(seed,n);const auto a=%s(seed,true);const auto b=%s(seed,false);", symbols["Make"+f.name], symbols["Needle"+f.name], symbols["Needle"+f.name])
		fmt.Fprintf(&harness, "WriteValues(%s<%s>(xs,start,count));WriteValues(%s<%s>(xs,start,0,a,b));WriteValues(%s<%s>(xs,start,count,a,b));WriteValues(%s<%s>(xs,start,count,a,b));%s<%s>(xs,a);WriteValues(xs);}\n", symbols["Delete"], f.cpp, symbols["Splice"], f.cpp, symbols["Splice"], f.cpp, symbols["ChangedSplice"], f.cpp, symbols["SpliceDiscard"], f.cpp)
	}
	harness.WriteString("std::cout<<'\\n';}}\n")
	cpp = append(cpp, []byte(harness.String())...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := spliceInputs()
	for _, row := range rows {
		input.WriteString(spliceInputText(row))
		want.WriteString(dynamicSpliceExpected(row))
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d distinct seed/length/start/count tuples × 12 families: deletion, two-element insertion/replacement, modified result and unchanged input; full raw floating bits and string bytes", len(rows))
}

func testDynamicSpliceEffects(t *testing.T) {
	cpp, symbols := dynamicAlgorithmTraceCPP(t, dynamicSpliceEffectsSource)
	harness := fmt.Sprintf("\n#include <iostream>\nint main(){std::int64_t n,start,count;while(std::cin>>n>>start>>count)std::cout<<%s(n,start,count)<<' '<<%s(n,start,count)<<' '<<%s()<<' '<<%s()<<' '<<%s()<<' '<<%s()<<' '<<%s()<<'\\n';}\n", symbols["Ordered"], symbols["Discard"], symbols["OnceOwner"], symbols["OnceConsume"], symbols["Compose"], symbols["Many"], symbols["Literals"])
	cpp = append(cpp, []byte(harness)...)
	checkNativeOwnerProgram(t, cpp)
	var input, want strings.Builder
	rows := 0
	for n := 0; n <= 3; n++ {
		for _, start := range []int64{-1 << 63, -4, -1, 0, 1, 3, 4, 1<<63 - 1} {
			for _, count := range []int64{-1 << 63, -1, 0, 1, 2, 1<<63 - 1} {
				fmt.Fprintln(&input, n, start, count)
				length := len(spliceReference(make([]int, n), start, count, 4, 5))
				original := n * 100
				if n > 0 {
					original += len("owned\x00🐱-012345678901234567890")
				}
				fmt.Fprintln(&want, 1234500+length, original, 123450845, 13, spliceCompositionScore(), 64, 2554+len("new\x00🐱-012345678901234567890"))
				rows++
			}
		}
	}
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d length/start/count rows; five ordered operands, owner borrows/consume, discarded owning results, local-arrow/extraction composition and 64 inserted elements", rows)
}
