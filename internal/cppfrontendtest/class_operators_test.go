package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"strings"
	"testing"
)

func TestCPPFrontendClassOperators(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": classOperatorsDefinition + classOperatorsEvaluation}, "main.kirsrc", sourcecompiler.Options{})
	raw, _, err := kir.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	again, err := kir.Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	raw2, _, err := kir.Encode(again)
	if err != nil || string(raw) != string(raw2) {
		t.Fatal("operator KIR transport", err)
	}
	for _, forbidden := range []string{`class:`, `class-new`, `member-call`} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatal("source-only operator metadata escaped", forbidden)
		}
	}
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	var fn kir.Function
	for _, f := range m.Functions {
		if f.Name == "Evaluate" {
			fn = f
		}
	}
	if fn.Symbol == "" {
		t.Fatal("missing evaluator")
	}
	driver := fmt.Sprintf(`%s
int main() {
  std::uint64_t x, y;
  while (std::cin >> x >> y) {
    const auto r = %s(x, y);
    if (std::array<std::uint64_t, 22>{%s} != reference(x, y)) {
      std::cerr << "operator mismatch at " << x << ", " << y << '\n';
      return 1;
    }
    std::cout << "ok\n";
  }
}`, nativeWordOperatorsReference, fn.Symbol, classOperatorObservations(t, fn))
	var input strings.Builder
	cases := nestedStorageInputs()
	for _, row := range cases {
		fmt.Fprintln(&input, uint64(row[0]), uint64(row[1]))
	}
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, driver...)), input.String(), strings.Repeat("ok\n", len(cases)),
		[]string{"O0", "O2", "gcc", "asan", "lsan", "valgrind"})
	t.Logf("%d input pairs and %d values and flags per mode match handwritten C++ operators", len(cases), len(cases)*22)
}
func TestCPPFrontendClassOperatorCompositions(t *testing.T) {
	for _, source := range []string{
		`class N{value:int64;operator +(b:N):N{return new N(this.value+b.value);}operator -():N{return new N(-this.value);}}function result():int64{const a=new N(20);const b=new N(22);return (a+b).value;}`,
		`class N{value:int64;operator +(b:int32):int64{return this.value+int64(b);}}function result():int64{return new N(20)+int32(22);}`,
		`class F{value:float32;operator +(b:F):F{return new F(this.value+b.value);}}function result():int64{return tryInteger<int64>((new F(float32(20))+new F(float32(22))).value).value;}`,
		`class W{value:uint64;operator +(b:W):W{const owned=box(this.value+b.value);return new W(boxRead(owned));}}function result():int64{return int64((new W(uint64(20))+new W(uint64(22))).value);}`,
		`class W{value:int64;operator ==(b:W):boolean{return this.value%10==b.value%10;}operator !=(b:W):boolean{return false;}}function result():int64{return !(new W(1)!=new W(2))?42:0;}`,
		`class W{value:int64;operator():int64{return this.value;}}function result():int64{return new W(42).operator();}`,
	} {
		m := standardTextModule(t, map[string]string{"main.kirsrc": source}, "main.kirsrc", sourcecompiler.Options{})
		cpp, err := kir.EmitExecutable(m, kir.BackendCPP)
		if err != nil {
			t.Fatal(err)
		}
		checkMapNativeModes(t, enumMapKeyChecked(cpp), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"})
	}
}
