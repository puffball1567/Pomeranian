package cppfrontendtest

import (
	"strings"
	"testing"

	"github.com/puffball1567/pomeranian/kir"
)

// Compare complete processes using the same driver and standard library.
// The reference reserves one buffer per result, including the embedded NUL.
func TestCPPFrontendStringAppendAllocations(t *testing.T) {
	const program = `function JoinParts(a:string,b:string):string{return a+"::"+b+"\0end";}
function result():int64{return 0;}`
	m := floatingClassificationModule(t, program)
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var symbol string
	for _, f := range m.Functions {
		if f.Name == "JoinParts" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing JoinParts")
	}
	const reference = `
#include <string>
static std::string join_parts(const std::string& a, const std::string& b) {
  std::string text;
  text.reserve(a.size() + 2 + b.size() + 4);
  text.append(a).append("::", 2).append(b).append("\0end", 4);
  return text;
}
`
	const driver = `
#include <cstdio>
int main() {
  const std::string a(4096, 'a'), b(73, 'b');
  for (int i = 0; i < 128; ++i) {
    const auto s = join_parts(a, b);
    if (s.size() != 4175 || s.compare(0, a.size(), a) != 0 ||
        s.compare(4096, 2, "::") != 0 || s.compare(4098, b.size(), b) != 0 ||
        s.compare(4171, 4, "\0end", 4) != 0) return 1;
  }
  std::puts("ok");
}
`
	want := runNativeAllocationProbe(t, reference+driver, "ok\n")
	got := runNativeAllocationProbe(t, string(cpp)+strings.ReplaceAll(driver, "join_parts", symbol), "ok\n")
	t.Logf("128 joins, generated %+v, handwritten %+v", got, want)
	if got.allocations > want.allocations || got.bytes > want.bytes {
		t.Fatal("string chain exceeded the single-buffer reference")
	}
}
