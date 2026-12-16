// @koichiro
#include "constant_intrinsics.hpp"
#include "constant_integer.hpp"
#include "bit_operations.hpp"
#include "checked_arithmetic.hpp"
#include <bit>
#include <stdexcept>

#include "integer_comparison.hpp"

namespace source_frontend {
namespace {
using namespace constant_integer;
Bits saturate(const std::string& operation, const std::string& type, Bits left, Bits right) {
  const auto limit = mask(type);
  if (type.front() == 'u') {
    if (operation == "saturating-add") return right > limit - left ? limit : left + right;
    if (operation == "saturating-sub") return right > left ? 0 : left - right;
    return right != 0 && left > limit / right ? limit : left * right;
  }
  const auto minimum = Bits(1) << (width(type) - 1);
  const auto maximum = minimum - 1;
  const bool left_negative = negative(left, type), right_negative = negative(right, type);
  if (operation == "saturating-mul") {
    const auto a = left_negative ? (Bits(0) - left) & limit : left;
    const auto b = right_negative ? (Bits(0) - right) & limit : right;
    const bool neg = left_negative != right_negative;
    const auto bound = neg ? minimum : maximum;
    if (b != 0 && a > bound / b) return neg ? minimum : maximum;
    return (neg ? Bits(0) - a * b : a * b) & limit;
  }
  const auto value = (operation == "saturating-add" ? left + right : left - right) & limit;
  const bool could_overflow = operation == "saturating-add"
      ? left_negative == right_negative : left_negative != right_negative;
  if (could_overflow && negative(value, type) != left_negative) return left_negative ? minimum : maximum;
  return value;
}
}

bool constant_builtin_name(const std::string& name) {
  return integer_comparison_name(name) || name == "fitsInteger" ||
      name == "min" || name == "max" || bit_count_name(name) ||
      bit_shape_name(name) || bit_transform_name(name) || saturating_arithmetic_name(name);
}
bool constant_intrinsic_kind(const std::string& kind) {
  return kind == "minmax" || kind == "bit-count" || kind == "bit-shape" ||
      kind == "bit-transform" || kind == "saturating-add" ||
      kind == "saturating-sub" || kind == "saturating-mul";
}
std::uint64_t evaluate_constant_intrinsic(const Expression& expression, const std::vector<std::uint64_t>& values) {
  using namespace constant_integer;
  const auto& type = expression.arguments.at(0).type;
  const auto bits = width(type);
  const auto limit = mask(type);
  const auto left = values.at(0);
  const auto& op = expression.text;
  if (expression.kind == "minmax") {
    auto selected = left;
    for (std::size_t i = 1; i < values.size(); ++i) {
      const auto candidate = values.at(i);
      const bool less = type.front() == 'i' ? signed_value(candidate, type) < signed_value(selected, type) : candidate < selected;
      if ((op == "min" && less) || (op == "max" && !less)) selected = candidate;
    }
    return selected;
  }
  if (expression.kind.rfind("saturating-", 0) == 0) return saturate(expression.kind, type, left, values.at(1));
  if (op == "popcount") return std::popcount(left);
  if (op == "countLeadingZeros") return std::countl_zero(left) - (64 - bits);
  if (op == "countTrailingZeros") return left == 0 ? bits : std::countr_zero(left);
  // Narrow constants occupy the low bits of a 64-bit storage word.
  if (op == "countLeadingOnes") return std::countl_one(left << (64 - bits));
  if (op == "countTrailingOnes") return std::countr_one(left & limit);
  if (op == "bitWidth") return std::bit_width(left);
  if (op == "hasSingleBit") return std::has_single_bit(left);
  if (op == "bitFloor") return std::bit_floor(left);
  if (op == "bitCeil") {
    if (left <= 1) return 1;
    const auto shift = std::bit_width(left - 1);
    if (shift >= bits) throw std::runtime_error("module constant bitCeil overflows its integer type");
    return Bits(1) << shift;
  }
  if (op == "rotateLeft" || op == "rotateRight") {
    // All widths divide 2^64: low count bits normalize signed and unsigned
    // counts alike, including the minimum signed value, without negating it.
    auto count = values.at(1) % bits;
    if (count == 0) return left;
    if (op == "rotateRight") count = bits - count;
    return ((left << count) | (left >> (bits - count))) & limit;
  }
  if (op == "reverseBits" || op == "reverseBytes") {
    const unsigned step = op == "reverseBits" ? 1 : 8;
    const auto chunk = (Bits(1) << step) - 1;
    auto remaining = left;
    Bits result = 0;
    for (unsigned index = 0; index < bits; index += step) {
      result = (result << step) | (remaining & chunk);
      remaining >>= step;
    }
    return result;
  }
  throw std::runtime_error("unsupported checked constant intrinsic: " + op);
}
}

// @spatial
// @initcheck
