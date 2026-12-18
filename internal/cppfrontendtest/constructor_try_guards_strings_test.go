package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strconv"
	"strings"
	"testing"
)

const constructorGuardStringSuffix = "-abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Explicit status selection models all protected exit sites without exceptions.
// Return complete binary strings rather than lengths or checksums.
func handwrittenConstructorGuardStrings(n uint64) [3]string {
	m := int64(n%97) - 48
	var code int64
	failed := true
	if m%7 == 0 {
		code = m + 5
	} else if m%3 == 0 {
		code = m + 7
	} else if m%5 == 0 {
		code = m - 11
	} else {
		failed = false
	}
	text := "pending\x00\xff" + strconv.FormatInt(m, 10) + "!"
	if failed {
		text = "caught\x00\xff" + strconv.FormatInt(code+1, 10)
	}
	text += constructorGuardStringSuffix
	return [3]string{text + "!", text, text}
}

func TestCPPFrontendConstructorTryGuardsStrings(t *testing.T) {
	for _, inverted := range []bool{false, true} {
		t.Run(fmt.Sprint(inverted), func(t *testing.T) {
			source := constructorTryGuardSource(false, inverted) + `function Strings(n:uint64):[3]string{let value=new Flow(n);value.text+="` + constructorGuardStringSuffix + `";const saved=value;const original=value.text;value.text+="!";return [value.text,saved.text,original];}`
			m := classStaticSetterModule(t, source, false)
			cpp, err := kir.EmitCPP(m)
			if err != nil {
				t.Fatal(err)
			}
			var symbol string
			for _, f := range m.Functions {
				if f.Name == "Strings" {
					symbol = f.Symbol
				}
			}
			if symbol == "" {
				t.Fatal("missing string evaluator")
			}
			driver := constructorTryFieldsCPPReference + checkedFixedWriterCPP() + fmt.Sprintf(`
int main(){std::uint64_t n;while(std::cin>>n){const auto actual=%s(n);auto text=constructor_try_fields_reference::Flow(n).text;text+="%s";const std::array<std::string,3> expected{text+"!",text,text};if(actual!=expected){return 1;}WriteValues(actual);std::cout<<'\n';}}`, symbol, constructorGuardStringSuffix)
			var input, want strings.Builder
			for _, pair := range nestedStorageInputs() {
				n := uint64(pair[0])
				fmt.Fprintln(&input, n)
				fmt.Fprint(&want, "3 ")
				for _, text := range handwrittenConstructorGuardStrings(n) {
					fmt.Fprint(&want, collectionToken(text).token, " ")
				}
				want.WriteByte('\n')
			}
			checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
			if !t.Failed() {
				t.Logf("%d inputs / %d complete binary strings match handwritten Go and C++ per completed native mode", len(nestedStorageInputs()), 3*len(nestedStorageInputs()))
			}
		})
	}
}
