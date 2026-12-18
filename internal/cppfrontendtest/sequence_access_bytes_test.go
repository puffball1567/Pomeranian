package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func sequenceByteSource() string {
	values := []string{`uint64(text.length)`}
	for _, index := range extractIndexTypes {
		for _, method := range []string{"at", "read"} {
			call := `text.` + method + `(` + index + `(index))`
			values = append(values, `(`+call+`.ok?uint64(1):uint64(0))`, `uint64(`+call+`.value)`)
		}
	}
	return `function ByteCase(text:string,index:int64):[33]uint64{return [` + strings.Join(values, ",") + `];}function result():int64{return 0;}`
}

func testSequenceBytes(t *testing.T) {
	m := floatingClassificationModule(t, sequenceByteSource())
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "ByteCase" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing byte case")
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	h := writer + `static unsigned Digit(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
static std::string ReadHex(const std::string& token){std::string out;for(std::size_t i=1;i+1<token.size();i+=2)out.push_back(static_cast<char>(Digit(token[i])*16+Digit(token[i+1])));return out;}
int main(){std::string text;std::int64_t index;while(std::cin>>text>>index){for(auto value:` + symbol + `(ReadHex(text),index))WriteValue(value);std::cout<<'\n';}}`
	rows := standardTextInputs()
	var all strings.Builder
	for i := 0; i < 256; i++ {
		all.WriteByte(byte(i))
	}
	for i := int64(-260); i <= 260; i++ {
		rows = append(rows, standardTextInput{value: all.String(), limit: i})
	}
	var input, want strings.Builder
	for _, r := range rows {
		fmt.Fprintln(&input, collectionToken(r.value).token, r.limit)
		fmt.Fprint(&want, len(r.value), " ")
		for _, index := range extractIndexTypes {
			for _, relative := range []bool{true, false} {
				pos := sequenceReferencePosition(index, uint64(r.limit), len(r.value), relative)
				ok, value := 0, 0
				if pos >= 0 {
					ok, value = 1, int(r.value[pos])
				}
				fmt.Fprint(&want, ok, " ", value, " ")
			}
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h)...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d byte-string/index rows × 33 full observations, all eight index widths, exhaustive byte positions and missing zero bytes match handwritten Go", len(rows))
}
