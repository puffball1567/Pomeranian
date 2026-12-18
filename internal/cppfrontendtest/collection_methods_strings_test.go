package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"strings"
	"testing"
)

func testCollectionMethodStrings(t *testing.T) {
	source := `import cpp {Traceuint64,Traceint64,Tracestring} from "output";function Runstring(x:uint64,p:int64):void{
const text=formatInteger(x)+"ababa\0\xff日本";const needle="aba";
Tracestring(text.concat("tail\0"));Tracestring(text.slice(1,len(text)-1));
Traceuint64(text.includes(needle,p)?uint64(1):uint64(0));Traceint64(text.indexOf(needle,p));Traceint64(text.lastIndexOf(needle,p));
Traceuint64(text.startsWith(needle,p)?uint64(1):uint64(0));Traceuint64(text.endsWith(needle,p)?uint64(1):uint64(0));
Tracestring(text.replace("aba","$&\0"));Tracestring(text.replaceAll("aba","$$\xff"));
}function result():int64{return 0;}`
	m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{CPPBindings: writeOutCatalog(t, optionalKnownBindings())})
	var input, want strings.Builder
	for _, row := range nestedStorageInputs() {
		x, p := row[0], int64(row[1])
		fmt.Fprintln(&input, x, p)
		text := fmt.Sprint(x) + "ababa\x00\xff日本"
		r := stringPositionOracle(text, "aba", p)
		values := []collectionValue{collectionToken(text + "tail\x00"), collectionToken(text[1 : len(text)-1]), collectionToken(r.includes), collectionToken(r.first), collectionToken(r.last), collectionToken(r.prefix), collectionToken(r.suffix), collectionToken(strings.Replace(text, "aba", "$&\x00", 1)), collectionToken(strings.ReplaceAll(text, "aba", "$$\xff"))}
		for _, v := range values {
			fmt.Fprint(&want, v.token, " ")
		}
		want.WriteByte('\n')
	}
	cpp := collectionMethodHarness(t, m, "Runstring", "std::uint64_t x;std::int64_t y;while(std::cin>>x>>y)")
	checkMapNativeModes(t, cpp, input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"}, collectionMethodInclude(t))
	t.Log("512 byte-string/position rows × nine full observations match handwritten Go")
}
