package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendStringOwners(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": stringOwnerSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	var fields []kir.RecordField
	for _, f := range m.Functions {
		if f.Name == "Observe" {
			symbol = f.Symbol
			fields, _ = kir.RecordInfo(f.Result)
		}
	}
	if symbol == "" {
		t.Fatal("missing Observe")
	}
	members := map[string]int{}
	for i, f := range fields {
		members[f.Name] = i
	}
	h := checkedFixedWriterCPP() + fmt.Sprintf(`
int main(){std::uint64_t x,y;while(std::cin>>x>>y){
 const auto a=std::to_string(x)+std::string("\0\xff",2)+std::string(80,'x');
 const auto b=std::to_string(y)+std::string("\0\xc0\xaf",3)+std::string(96,'y');
 const auto r=%s(a,b);std::cout<<r.F%d<<' ';WriteValues(r.F%d);std::cout<<'\n';}}
`, symbol, members["flags"], members["values"])
	var input, want strings.Builder
	rows := nestedStorageInputs()
	for _, row := range rows {
		fmt.Fprintln(&input, row[0], row[1])
		a := fmt.Sprint(row[0]) + "\x00\xff" + strings.Repeat("x", 80)
		b := fmt.Sprint(row[1]) + "\x00\xc0\xaf" + strings.Repeat("y", 96)
		// Independent Go ownership model: observe a copied string, update its
		// pointee, move the pointer, then retain the copied value after release.
		owner := new(string)
		*owner = a
		before, observed := *owner, *owner
		*owner = b
		after := *owner
		moved := owner
		owner = nil
		drained := *moved
		moved = nil
		fmt.Fprint(&want, "3 8 ")
		for _, s := range []string{before, observed, after, drained, "", b, b, a} {
			fmt.Fprint(&want, collectionToken(s).token, " ")
		}
		want.WriteByte('\n')
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), input.String(), want.String(), []string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d handwritten Go comparisons: string Box read/write/consume, lexical Ref snapshots, record fields, null Ref and NUL/invalid UTF-8 long payloads", len(rows))
}
