package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendArgumentContext(t *testing.T) {
	if !t.Run("Transport", testArgumentContextTransport) {
		return
	}
	ok := t.Run("Matrix", testArgumentContextMatrix)
	ok = t.Run("Effects", testArgumentContextEffects) && ok
	if ok {
		t.Run("CompilerMemory", testArgumentContextMemory)
	}
}
func testArgumentContextTransport(t *testing.T) {
	m := standardTextModule(t, argumentContextFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(decoded)
	if err != nil || !bytes.Equal(data, again) || bytes.Contains(data, []byte("parameter-comparable:")) {
		t.Fatal("unstable contextual transport/private type tags escaped", err)
	}
	if _, err := kir.EmitCPP(decoded); err != nil {
		t.Fatal(err)
	}
}
func testArgumentContextMatrix(t *testing.T) {
	m := standardTextModule(t, argumentContextFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString("int main(){std::uint64_t x,y;int flag;while(std::cin>>x>>y>>flag){")
	for _, f := range collectionFixtures() {
		fn := functions["Run"+f.name]
		fmt.Fprintf(&h, "{const auto r=%s(x,y,flag!=0);", fn.Symbol)
		for _, name := range argumentContextArrays {
			fmt.Fprintf(&h, "WriteValues(r.%s);", collectionResultSlot(t, fn.Result, name))
		}
		for _, name := range []string{"scalars", "pair"} {
			fmt.Fprintf(&h, "for(auto v:r.%s)WriteValue(v);", collectionResultSlot(t, fn.Result, name))
		}
		h.WriteByte('}')
	}
	fmt.Fprintf(&h, "WriteValue(%s());std::cout<<'\\n';}}", functions["result"].Symbol)
	rows := genericUpdateInputs()
	for i, row := range rows {
		flag := i%2 == 0
		fmt.Fprintln(&input, row[0], row[1], boolDigit(flag))
		for _, f := range collectionFixtures() {
			want.WriteString(argumentContextExpected(f, row[0], row[1], flag))
		}
		want.WriteString("42 \n")
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"gcc", "O0", "O2", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs × twelve types: ten complete arrays and eleven values match handwritten Go across earlier-operand contexts, literals, callbacks/null, nested records, partial dependencies, spreads/rest and independent copies; default uint8 does not bias inferred int64(300)", len(rows))
}
