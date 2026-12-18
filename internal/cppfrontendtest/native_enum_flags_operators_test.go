package cppfrontendtest

import (
	"fmt"
	"github.com/puffball1567/pomeranian/internal/sourcecompiler"
	"github.com/puffball1567/pomeranian/kir"
	"testing"
)

const enumFlagOperatorSource = `type E=CppEnum<"enum_flag_operators.hpp","enum_fixture::U8",uint8>;
function result():int64{const a=enumFromValue<E>(uint8(129));const b=enumFromValue<E>(uint8(64));return enumValue(enumOr(a,b))==uint8(193)&&enumValue(enumAnd(a,b))==uint8(0)&&enumValue(enumXor(a,b))==uint8(193)&&enumValue(enumNot(a))==uint8(126)&&enumValue(enumWithout(a,b))==uint8(129)&&!enumHasAll(a,b)&&!enumHasAny(a,b)?42:0;}`

func TestCPPFrontendNativeEnumFlagsOperators(t *testing.T) {
	m := standardTextModule(t, map[string]string{"main.kirsrc": enumFlagOperatorSource}, "main.kirsrc", sourcecompiler.Options{})
	cpp, err := kir.EmitCPP(m)
	if err != nil {
		t.Fatal(err)
	}
	symbol := ""
	for _, f := range m.Functions {
		if f.Name == "result" {
			symbol = f.Symbol
		}
	}
	if symbol == "" {
		t.Fatal("missing entry")
	}
	h := fmt.Sprintf("\n#include <cstdio>\nint main(){if(%s()!=42||enum_fixture::flag_operator_calls!=0)return 1;std::puts(\"42\");}\n", symbol)
	checkMapNativeModes(t, enumMapKeyChecked(append(cpp, h...)), "", "42\n", []string{"O0", "O2", "gcc", "asan", "valgrind"}, "-Itestdata")
}
