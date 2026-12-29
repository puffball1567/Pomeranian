// @koichiro
#include "floating_math.hpp"
#include "floating_point.hpp"
#include "overload_numeric.hpp"
#include "scalar_types.hpp"
#include <cmath>
#include <stdexcept>
#include <string_view>
#include <utility>

namespace source_frontend {
namespace {
template<class T> using UnaryMath = T (*)(T);

template<class T> UnaryMath<T> floating_math_function(std::string_view name) {
  struct Operation {
    std::string_view name;
    UnaryMath<T> apply;
  };
  constexpr Operation operations[] = {
    {"abs", [](T v) { return std::fabs(v); }},
    {"floor", [](T v) { return std::floor(v); }},
    {"ceil", [](T v) { return std::ceil(v); }},
    {"trunc", [](T v) { return std::trunc(v); }},
    {"round", [](T v) { return std::round(v); }},
    {"sqrt", [](T v) { return std::sqrt(v); }},
    {"cbrt", [](T v) { return std::cbrt(v); }},
    {"sin", [](T v) { return std::sin(v); }},
    {"cos", [](T v) { return std::cos(v); }},
    {"tan", [](T v) { return std::tan(v); }},
    {"asin", [](T v) { return std::asin(v); }},
    {"acos", [](T v) { return std::acos(v); }},
    {"atan", [](T v) { return std::atan(v); }},
    {"sinh", [](T v) { return std::sinh(v); }},
    {"cosh", [](T v) { return std::cosh(v); }},
    {"tanh", [](T v) { return std::tanh(v); }},
    {"asinh", [](T v) { return std::asinh(v); }},
    {"acosh", [](T v) { return std::acosh(v); }},
    {"atanh", [](T v) { return std::atanh(v); }},
    {"exp", [](T v) { return std::exp(v); }},
    {"exp2", [](T v) { return std::exp2(v); }},
    {"expm1", [](T v) { return std::expm1(v); }},
    {"log", [](T v) { return std::log(v); }},
    {"log2", [](T v) { return std::log2(v); }},
    {"log10", [](T v) { return std::log10(v); }},
    {"log1p", [](T v) { return std::log1p(v); }},
  };
  for (const auto& operation : operations) {
    if (operation.name == name) return operation.apply;
  }
  return nullptr;
}

template<class T> T apply_floating_math(const std::string& name, T value) {
  const auto apply = floating_math_function<T>(name);
  if (apply == nullptr) throw std::runtime_error("unsupported floating math operation: " + name);
  return apply(value);
}
}

bool floating_math_name(const std::string& name) {
  return floating_math_function<float>(name) != nullptr;
}

float evaluate_floating_math(const std::string& name, float value) { return apply_floating_math(name, value); }
double evaluate_floating_math(const std::string& name, double value) { return apply_floating_math(name, value); }

void check_floating_math(Expression& expression) {
  if (!expression.type_arguments.empty() || expression.arguments.size() != 1)
    throw std::runtime_error("floating math requires one argument and no type arguments");
  auto& argument = expression.arguments.at(0);
  const bool integral = argument.type == "bool" ||
                        (integer_type(argument.type) && !integer_parameter_type(argument.type));
  if (integral && expression.text == "abs")
    // C++ selects the integer std::abs overloads, not a double conversion.
    throw std::runtime_error("abs requires a float32/float64 value or floating parameter; integer abs is not provided");
  // <cmath> provides additional overloads for every integer type, including
  // bool, that convert the argument to double ([cmath.syn]/2).
  if (integral) {
    Expression source;
    std::swap(source, argument);
    argument = convert_overload_argument(std::move(source), "f64");
  }
  if (!floating_type(argument.type) && !floating_parameter_type(argument.type))
    throw std::runtime_error("floating math requires one integer, float32/float64 value or floating parameter and no type arguments");
  expression.type = argument.type;
}
}

// @spatial
// @initcheck
