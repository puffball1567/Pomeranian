// @koichiro
#include "bit_operations.hpp"
#include "scalar_types.hpp"
#include "native_enums.hpp"
#include <stdexcept>

namespace source_frontend {
bool bit_count_name(const std::string& name) {
  return name == "popcount" || name == "countLeadingZeros" || name == "countTrailingZeros" ||
         name == "countLeadingOnes" || name == "countTrailingOnes";
}
bool bit_shape_name(const std::string& name) {
  return name == "bitWidth" || name == "bitFloor" || name == "bitCeil" || name == "hasSingleBit";
}
void check_bit_shape(Expression& expression) {
  if (!expression.type_arguments.empty()) throw std::runtime_error("bit shape does not accept type arguments");
  if (expression.arguments.size() != 1) throw std::runtime_error("bit shape requires one operand");
  const auto& input = expression.arguments.at(0);
  if (!unsigned_integer_type(input.type) && !native_enum_type(input.type)) throw std::runtime_error("bit shape requires an unsigned integer, unsignedInteger parameter or scoped native enum");
  if (native_enum_type(input.type) && expression.text == "bitCeil")
    throw std::runtime_error("native enum bit ceiling requires tryBitCeil for checked overflow");
  expression.type = expression.text == "bitWidth" ? "i64" : expression.text == "hasSingleBit" ? "bool" : input.type;
}
bool bit_transform_name(const std::string& name) {
  return name == "rotateLeft" || name == "rotateRight" || name == "reverseBits" || name == "reverseBytes";
}
void check_bit_transform(Expression& expression) {
  if (!expression.type_arguments.empty()) throw std::runtime_error("bit transform does not accept type arguments");
  const bool rotation = expression.text == "rotateLeft" || expression.text == "rotateRight";
  if (expression.arguments.size() != (rotation ? 2u : 1u)) throw std::runtime_error("bit transform argument count mismatch");
  const auto& input = expression.arguments.at(0);
  if (!unsigned_integer_type(input.type) && !native_enum_type(input.type)) throw std::runtime_error("bit transform requires an unsigned integer, unsignedInteger parameter or scoped native enum");
  if (rotation && !integer_type(expression.arguments.at(1).type)) throw std::runtime_error("rotation count requires a fixed-width integer");
  expression.type = input.type;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
