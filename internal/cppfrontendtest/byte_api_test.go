package cppfrontendtest

import (
	"bytes"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendByteAPI(t *testing.T) {
	m := standardTextModule(t, byteAPIFiles(), "main.kirsrc", sourcecompiler.Options{})
	data, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	m, err = kir.Decode(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _, err := kir.Encode(m)
	if err != nil || !bytes.Equal(data, again) {
		t.Fatal("byte API transport", err)
	}
	if _, err := kir.EmitGo(m, "generated"); err == nil {
		t.Fatal("dynamic byte storage accepted by removed Go route")
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Run" {
			fn = f
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing byte observer")
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString(`static unsigned Digit(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
static std::string ReadHex(const std::string& token){std::string out;for(std::size_t i=1;i+1<token.size();i+=2)out.push_back(static_cast<char>(Digit(token[i])*16+Digit(token[i+1])));return out;}
int main(){std::string token;while(std::cin>>token){`)
	fmt.Fprintf(&h, "const auto row=%s(ReadHex(token));for(const auto& a:row.%s)WriteValues(a);for(const auto& s:row.%s)WriteValue(s);for(auto v:row.%s)WriteValue(v);std::cout<<'\\n';}}", fn.Symbol, collectionResultSlot(t, fn.Result, "arrays"), collectionResultSlot(t, fn.Result, "texts"), collectionResultSlot(t, fn.Result, "metrics"))
	for _, s := range dynamicBytesInputs() {
		fmt.Fprintln(&input, collectionToken(s).token)
		byteAPIExpected(&want, s)
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h.String())...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Log("320 full-byte inputs: six complete byte arrays, seven strings and two metrics match handwritten Go; method/stdlib/function-value calls, fixed arrays, literal selectors, source diamonds and independent copies")
}
