package kir

import (
	"strings"
	"testing"
)

func TestCPPDynamicScalarLiterals(t *testing.T) {
	for _, typ := range []Type{TypeU8, TypeI16, TypeI64, TypeU64, TypeBool, TypeF32, TypeF64} {
		value := ownedVar("value", typ)
		e := Expression{Op: "dynamic-new", Type: DynamicArrayType(typ), Arguments: []Expression{value, value}}
		code := emitCPPDynamicArray(e, []string{"first", "second"})
		if !cppScalarVectorLiteral(e) || strings.Contains(code, "push_back") ||
			strings.Count(code, "static_cast<"+cppType(typ)+">") != 2 ||
			strings.Index(code, "first") >= strings.Index(code, "second") {
			t.Errorf("literal %s: %s", typ, code)
		}
		e.Arguments[0] = ownedCall("next", typ)
		code = emitCPPDynamicArray(e, []string{"next()", "second"})
		if cppScalarVectorLiteral(e) || strings.Count(code, "next()") != 1 || !strings.Contains(code, "reserve(2)") {
			t.Errorf("effectful literal %s: %s", typ, code)
		}
	}
	for _, typ := range []Type{TypeString, OwnedScalarType(TypeU32), ArrayType(4, TypeU8), DynamicArrayType(TypeI64)} {
		e := Expression{Op: "dynamic-new", Type: DynamicArrayType(typ), Arguments: []Expression{ownedVar("item", typ)}}
		if cppScalarVectorLiteral(e) {
			t.Errorf("non-scalar element %s used list initialization", typ)
		}
	}
}

func TestCPPDynamicSequenceBounds(t *testing.T) {
	const harness = `
#include <array>
#include <cstdint>
#include <limits>
#include <vector>
template<class I> bool check(I index, std::size_t size) {
  const auto plain = kir_sequence_position(size,index,false);
  const auto relative = kir_sequence_position(size,index,true);
  if constexpr (std::is_signed_v<I>) {
    if (index < 0) {
      const auto distance = static_cast<std::uint64_t>(-(index+1))+1;
      return plain == size && relative == (distance > size ? size : size-distance);
    }
  }
  const auto value = static_cast<std::uint64_t>(index);
  return plain == (value < size ? value : size) && relative == plain;
}
int main() {
  for (std::size_t size = 0; size <= 65; ++size) {
    for (int n=-128; n<=127; ++n) {
      if (!check(static_cast<std::int8_t>(n),size) || !check(static_cast<std::uint8_t>(n),size)) return 1;
    }
    if (!check(std::numeric_limits<std::int64_t>::min(),size) ||
        !check(std::numeric_limits<std::int64_t>::max(),size) ||
        !check(std::numeric_limits<std::uint64_t>::max(),size)) return 2;
  }
  const std::vector<bool> bits{true,false};
  if (!kir_sequence_or<bool>(bits,-2,false,true) || kir_sequence_or<bool>(bits,-2,false,false)) return 3;
  if (kir_sequence_or<bool>(bits,-1,true,true) || !kir_sequence_or<bool>(bits,-3,true,true)) return 4;
  return 0;
}
`
	runCPPWordChecks(t, "// @koichiro file\n// @refcheck file\n// @spatial file\n// @initcheck file\n"+cppPrelude+cppSequenceAccessPrelude+harness)
}
