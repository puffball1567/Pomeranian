// @koichiro
#include "constant_floating.hpp"
#include "constant_floating_values.hpp"
#include "constant_integer.hpp"
#include "constant_integer_conversion.hpp"
#include "floating_math.hpp"
#include "floating_neighbors.hpp"
#include "floating_point.hpp"
#include <bit>
#include <charconv>
#include <cmath>
#include <limits>
#include <stdexcept>

namespace source_frontend {
namespace {
Expression boolean(bool value) { return Expression{"boolean", value ? "true" : "false", {}, "bool"}; }
template<class T> Expression evaluate(const Expression& value) {
  using namespace constant_floating;
  if (value.kind == "floating-literal") {
    T result = 0;
    const auto parsed = std::from_chars(value.text.data(), value.text.data() + value.text.size(), result, std::chars_format::general);
    if (parsed.ec != std::errc{} || parsed.ptr != value.text.data() + value.text.size())
      throw std::runtime_error("invalid floating constant literal");
    return store(result);
  }
  const auto& first = value.arguments.at(0);
  if (value.kind == "convert") return store(converted<T>(first));
  const T left = read<T>(first);
  const auto& op = value.text;
  if (value.kind == "float-classify") {
    if (op == "finite") return boolean(std::isfinite(left));
    if (op == "nan") return boolean(std::isnan(left));
    if (op == "infinite") return boolean(std::isinf(left));
    if (op == "negative") return boolean(std::signbit(left));
  }
  if (value.kind == "unary") {
    if (op == "+") return store(left);
    if (op == "-") return store(-left);
  }
  if (value.kind == "minmax") {
    T result = left;
    for (std::size_t i = 1; i < value.arguments.size(); ++i) {
      const auto next = read<T>(value.arguments.at(i));
      if (std::isnan(result) || std::isnan(next)) result = std::numeric_limits<T>::quiet_NaN();
      else if (result == next && result == T{0}) {
        const bool negative = op == "min" ? std::signbit(result) || std::signbit(next)
                                          : std::signbit(result) && std::signbit(next);
        result = negative ? -T{0} : T{0};
      } else if ((op == "min" && next < result) || (op == "max" && next > result)) result = next;
    }
    return store(result);
  }
  if (value.kind == "binary") {
    const T right = read<T>(value.arguments.at(1));
    if (op == "==") return boolean(left == right);
    if (op == "!=") return boolean(left != right);
    if (op == "<") return boolean(left < right);
    if (op == "<=") return boolean(left <= right);
    if (op == ">") return boolean(left > right);
    if (op == ">=") return boolean(left >= right);
    // Store each individual source result, retaining its width and preventing
    // contraction with a surrounding operation during compiler optimization.
    if (op == "+") { volatile T result = left + right; return store(T(result)); }
    if (op == "-") { volatile T result = left - right; return store(T(result)); }
    if (op == "*") { volatile T result = left * right; return store(T(result)); }
    if (op == "/") { volatile T result = left / right; return store(T(result)); }
  }
  throw std::runtime_error("unsupported floating constant operation");
}
Expression bit_cast(const Expression& value) {
  using namespace constant_floating;
  const auto& source = value.arguments.at(0);
  std::uint64_t bits = 0;
  if (floating_type(source.type)) {
    if (source.kind != "bit-cast") throw std::runtime_error("bitCast requires a folded floating constant");
    bits = integer_bits(source.arguments.at(0));
  } else if (integer_type(source.type)) bits = integer_bits(source);
  else throw std::runtime_error("constant bitCast requires fixed integer or floating scalar values");
  if (value.type == "f32") return store(std::bit_cast<float>(static_cast<std::uint32_t>(bits)));
  if (value.type == "f64") return store(std::bit_cast<double>(bits));
  if (!integer_type(value.type)) throw std::runtime_error("constant bitCast requires a scalar result");
  return Expression{"literal", value.type.front() == 'i'
      ? std::to_string(constant_integer::signed_value(bits, value.type)) : std::to_string(bits), {}, value.type};
}
}
bool constant_floating_builtin(const std::string& name) {
  return name == "isFinite" || name == "isNaN" || name == "isInfinite" || name == "signBit" ||
      floating_math_name(name) || !floating_neighbor_operation(name).empty();
}
bool constant_floating_operation(const Expression& value) {
  if (value.kind == "floating-literal" || value.kind == "bit-cast" || value.kind == "float-classify" ||
      constant_floating_math_kind(value.kind)) return true;
  if (value.kind != "unary" && value.kind != "binary" && value.kind != "convert" && value.kind != "minmax") return false;
  return floating_type(value.type) || (!value.arguments.empty() && floating_type(value.arguments.at(0).type));
}
Expression fold_floating_constant(const Expression& value) {
  if (value.kind == "convert" && integer_type(value.type)) return fold_truncating_floating_constant(value);
  constant_floating::require_environment();
  if (value.kind == "bit-cast") return bit_cast(value);
  if (constant_floating_math_kind(value.kind)) return fold_floating_math_constant(value);
  const auto& type = floating_type(value.type) ? value.type : value.arguments.at(0).type;
  return type == "f32" ? evaluate<float>(value) : evaluate<double>(value);
}
bool equal_floating_constants(const Expression& left, const Expression& right) {
  return left.type == "f32" ? constant_floating::read<float>(left) == constant_floating::read<float>(right)
                            : constant_floating::read<double>(left) == constant_floating::read<double>(right);
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
