package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

const byteSnapshotResult = `{keys:Array<int64>,values:Array<uint8>,entries:Array<{index:int64,value:uint8}>,original:string}`

func sequenceSnapshotByteSource() string {
	return `function ByteSnapshots(text:string):` + byteSnapshotResult + `{return {keys:text.keys(),values:text.values(),entries:text.entries(),original:text};}
function ByteLoop(text:string):` + byteSnapshotResult + `{let keys:Array<int64>=[];let values:Array<uint8>=[];let entries:Array<{index:int64,value:uint8}>=[];
for(const [index,value] of text.entries()){keys=append(keys,index);values=append(values,value);entries=append(entries,{index,value});}return {keys,values,entries,original:text};}
function result():int64{return 0;}`
}

func testSequenceSnapshotBytes(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": sequenceSnapshotByteSource()}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	writer, _, _ := strings.Cut(dynamicFlatMapWriterCPP, "int main()")
	var h strings.Builder
	h.WriteString(writer)
	h.WriteString(`static unsigned Digit(char c){return c<='9'?static_cast<unsigned>(c-'0'):static_cast<unsigned>(c-'a'+10);}
static std::string ReadHex(const std::string& token){std::string out;for(std::size_t i=1;i+1<token.size();i+=2)out.push_back(static_cast<char>(Digit(token[i])*16+Digit(token[i+1])));return out;}
int main(){std::string text;while(std::cin>>text){`)
	for _, name := range []string{"ByteSnapshots", "ByteLoop"} {
		var f kir.Function
		for _, fn := range m.Functions {
			if fn.Name == name {
				f = fn
			}
		}
		if f.Symbol == "" {
			t.Fatal(name)
		}
		fmt.Fprintf(&h, `{const auto row=%s(ReadHex(text));`, f.Symbol)
		for _, field := range []string{"keys", "values", "entries", "original"} {
			slot, typ, ok := kir.RecordFieldInfo(f.Result, field)
			if !ok {
				t.Fatal(field)
			}
			switch field {
			case "keys", "values":
				fmt.Fprintf(&h, `WriteValues(row.F%d);`, slot)
			case "original":
				fmt.Fprintf(&h, `WriteValue(row.F%d);`, slot)
			case "entries":
				element, _ := kir.DynamicArrayInfo(typ)
				index, _, _ := kir.RecordFieldInfo(element, "index")
				value, _, _ := kir.RecordFieldInfo(element, "value")
				fmt.Fprintf(&h, `std::cout<<row.F%d.size()<<' ';for(const auto& e:row.F%d){WriteValue(e.F%d);WriteValue(e.F%d);}`, slot, slot, index, value)
			}
		}
		h.WriteString("}")
	}
	h.WriteString("std::cout<<'\\n';}}")
	var rows []string
	for _, row := range standardTextInputs() {
		rows = append(rows, row.value)
	}
	var all strings.Builder
	for i := 0; i < 256; i++ {
		rows = append(rows, string([]byte{byte(i)}))
		all.WriteByte(byte(i))
	}
	rows = append(rows, all.String())
	var input, want strings.Builder
	for _, text := range rows {
		fmt.Fprintln(&input, collectionToken(text).token)
		for implementation := 0; implementation < 2; implementation++ {
			fmt.Fprint(&want, len(text), " ")
			for i := range []byte(text) {
				fmt.Fprint(&want, i, " ")
			}
			fmt.Fprint(&want, len(text), " ")
			for _, b := range []byte(text) {
				fmt.Fprint(&want, b, " ")
			}
			fmt.Fprint(&want, len(text), " ")
			for i, b := range []byte(text) {
				fmt.Fprint(&want, i, " ", b, " ")
			}
			fmt.Fprint(&want, collectionToken(text).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, append(cpp, []byte(h.String())...), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d byte-string rows × two implementations: every key, value, associated entry and original byte match handwritten Go, including all 256 byte values", len(rows))
}
