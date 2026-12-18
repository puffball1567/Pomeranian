package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendGenericIntegerText(t *testing.T) {
	if !t.Run("Transport", testGenericIntegerTextTransport) {
		return
	}
	ok := t.Run("Matrix", testGenericIntegerTextMatrix)
	ok = t.Run("Effects", testGenericIntegerTextEffects) && ok
	if ok {
		t.Run("CompilerMemory", testGenericIntegerTextMemory)
	}
}

func testGenericIntegerTextTransport(t *testing.T) {
	m := standardTextModule(t, genericIntegerTextFiles(), "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("unstable integer text transport", err)
	}
	cpp, err := kir.EmitCPP(decoded)
	if err != nil || bytes.Contains(cpp, []byte("__FAST_MATH__")) {
		t.Fatal("integer text emission/profile", err)
	}
	genericIntegerTextEffectsModule(t)
	for i, c := range genericIntegerTextCompilerInputs(t) {
		out, diag, err := invoke(t, buildFrontend(t), "", "--source-file", c.path)
		if c.reject {
			requireOrderedNumericRejection(t, i, out, diag, err)
		} else if err != nil || len(out) == 0 || diag != "" {
			t.Fatal("valid integer text rejected", i, err, diag)
		}
	}
}

func testGenericIntegerTextMatrix(t *testing.T) {
	m := standardTextModule(t, genericIntegerTextFiles(), "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	functions := map[string]kir.Function{}
	for _, f := range m.Functions {
		functions[f.Name] = f
	}
	var h, input, want strings.Builder
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	h.WriteString(writer)
	h.WriteString(`static unsigned TextHex(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
int main(){int mode;while(std::cin>>mode){if(mode==0){std::uint64_t seed;std::int64_t base;std::cin>>seed>>base;`)
	for _, to := range numericConstraintFamilies()[:8] {
		fn := functions["Format"+to.name]
		fmt.Fprintf(&h, "{const auto v=%s(seed,base);", fn.Symbol)
		for _, name := range []string{"texts", "values", "flags"} {
			field, _, _ := kir.RecordFieldInfo(fn.Result, name)
			fmt.Fprintf(&h, "for(const auto& x:v.F%d)WriteValue(x);", field)
		}
		h.WriteString("}")
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}else{std::string hex;std::int64_t base;std::cin>>hex>>base;std::string text;for(std::size_t i=1;i+1<hex.size();i+=2)text.push_back(static_cast<char>(TextHex(hex[i])*16+TextHex(hex[i+1])));", functions["Legacy"].Symbol)
	for _, to := range numericConstraintFamilies()[:8] {
		fn := functions["Parse"+to.name]
		fmt.Fprintf(&h, "{const auto v=%s(text,base);", fn.Symbol)
		for _, name := range []string{"values", "flags"} {
			field, _, _ := kir.RecordFieldInfo(fn.Result, name)
			fmt.Fprintf(&h, "for(const auto& x:v.F%d)WriteValue(x);", field)
		}
		h.WriteString("}")
	}
	fmt.Fprintf(&h, "std::cout<<%s()<<'\\n';}}}", functions["Legacy"].Symbol)
	count := 0
	for _, seed := range genericIntegerTextSeeds() {
		for base := 2; base <= 36; base++ {
			fmt.Fprintln(&input, 0, seed, base)
			want.WriteString(genericIntegerTextFormatExpected(seed, base))
			count++
		}
	}
	rows := genericIntegerTextParseInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, 1, collectionToken(row.text).token, row.base)
		want.WriteString(genericIntegerTextParseExpected(row))
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d format groups and %d parse groups across eight integer widths/types and eight radix types: every formatted byte, parsed value, fallback and success flag matches handwritten Go for bases 2..36", count, len(rows))
}
