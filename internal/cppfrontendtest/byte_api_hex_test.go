package cppfrontendtest

import (
	"encoding/hex"
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendByteAPIHex(t *testing.T) {
	const source = `import {encodeHex,decodeHex} from "std/text";
function Run(value:string):{texts:[5]string;flags:[5]boolean}{const a=value.encodeHex();const b=value.decodeHex();const enc=encodeHex(value);const dec=decodeHex(value);const round=decodeHex(enc.value);return {texts:[a.value,b.value,enc.value,dec.value,round.value],flags:[a.ok,b.ok,enc.ok,dec.ok,round.ok]};}function result():int64{return 42;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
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
		t.Fatal("missing hex observer")
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h, input, want strings.Builder
	h.WriteString(writer)
	h.WriteString(`static unsigned Digit(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
static std::string ReadHex(const std::string& token){std::string out;for(std::size_t i=1;i+1<token.size();i+=2)out.push_back(static_cast<char>(Digit(token[i])*16+Digit(token[i+1])));return out;}
int main(){std::string token;while(std::cin>>token){`)
	fmt.Fprintf(&h, "const auto row=%s(ReadHex(token));for(const auto& s:row.%s)WriteValue(s);for(auto f:row.%s)WriteValue(f);std::cout<<'\\n';}}", fn.Symbol, collectionResultSlot(t, fn.Result, "texts"), collectionResultSlot(t, fn.Result, "flags"))
	rows := textHexInputs()
	for _, r := range rows {
		value := r.separator
		fmt.Fprintln(&input, collectionToken(value).token)
		encoded := hex.EncodeToString([]byte(value))
		decoded, err := hex.DecodeString(value)
		if err != nil {
			decoded = nil
		}
		for _, s := range []string{encoded, string(decoded), encoded, string(decoded), value} {
			fmt.Fprint(&want, collectionToken(s).token, " ")
		}
		for _, f := range []bool{true, err == nil, true, err == nil, true} {
			fmt.Fprint(&want, collectionToken(f).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, []byte(h.String())...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d hexadecimal input rows: five full strings and five flags match encoding/hex; every two-byte input, strict failure with no partial bytes and method/standard round trips", len(rows))
}
