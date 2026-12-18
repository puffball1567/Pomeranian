package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendConstructorAbandonedDifferential(t *testing.T) {
	for _, inverted := range []bool{false, true} {
		t.Run(fmt.Sprint(inverted), func(t *testing.T) {
			m := classStaticSetterModule(t, constructorAbandonedSource(true, inverted), true)
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			var words, texts string
			for _, f := range m.Functions {
				if f.Name == "Evaluate" {
					words = f.Symbol
				}
				if f.Name == "Texts" {
					texts = f.Symbol
				}
				if strings.HasPrefix(f.Name, "$constructor_leaf_") && f.Throws {
					t.Fatal("initializer error escaped", f.Name)
				}
			}
			if words == "" || texts == "" {
				t.Fatal("missing evaluators")
			}
			driver := constructorAbandonedCPPReference + checkedFixedWriterCPP() + fmt.Sprintf(`
int main(){std::uint64_t n;while(std::cin>>n){const auto words=%s(n,0);const auto texts=%s(n);const auto expected=abandoned_reference::observe(n);if(words!=expected.words||texts!=expected.texts){return 1;}WriteValues(words);WriteValues(texts);std::cout<<'\n';}}`, words, texts)
			var input, want strings.Builder
			for _, pair := range nestedStorageInputs() {
				n := uint64(pair[0])
				fmt.Fprintln(&input, n)
				w, texts := handwrittenConstructorAbandoned(n)
				fmt.Fprint(&want, "10 ")
				for _, v := range w {
					fmt.Fprint(&want, v, " ")
				}
				fmt.Fprint(&want, "3 ")
				for _, s := range texts {
					fmt.Fprint(&want, collectionToken(s).token, " ")
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, "-Itestdata")
			if !t.Failed() {
				t.Logf("%d inputs / %d complete words and %d binary strings match handwritten Go and C++ per completed native mode", len(nestedStorageInputs()), 10*len(nestedStorageInputs()), 3*len(nestedStorageInputs()))
			}
		})
	}
}
