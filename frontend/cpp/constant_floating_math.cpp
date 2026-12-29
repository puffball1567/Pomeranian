// @koichiro file
// @spatial
// @initcheck
#include "constant_floating.hpp"
#include "constant_floating_values.hpp"
#include "floating_math.hpp"
#include <cmath>
#include <limits>
#include <stdexcept>

namespace source_frontend {
namespace {
template<class T> Expression fold_math(const Expression& expression) {
  using constant_floating::read;
  using constant_floating::store;
  const T value = read<T>(expression.arguments.at(0));
  const auto& op = expression.text;
  if (expression.kind == "float-math") return store(evaluate_floating_math(op, value));
  if (op == "copy-sign") return store(std::copysign(value, read<T>(expression.arguments.at(1))));
  if (op == "next-after") return store(std::nextafter(value, read<T>(expression.arguments.at(1))));
  constexpr T infinity = std::numeric_limits<T>::infinity();
  if (op == "next-up") return store(std::nextafter(value, infinity));
  if (op == "next-down") return store(std::nextafter(value, -infinity));
  throw std::runtime_error("unsupported floating constant operation: " + op);
}
}

bool constant_floating_math_kind(const std::string& kind) {
  return kind == "float-math" || kind == "float-neighbor";
}

Expression fold_floating_math_constant(const Expression& value) {
  return value.type == "f32" ? fold_math<float>(value) : fold_math<double>(value);
}
}
