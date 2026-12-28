// @koichiro file
// @spatial file
// @initcheck file
#include "overload_numeric.hpp"
#include "integer_promotion.hpp"
#include "floating_point.hpp"
#include "native_enums.hpp"
#include "scalar_types.hpp"
#include <string>
#include <utility>

namespace source_frontend {
namespace {
bool arithmetic_scalar(const std::string& type) {
  return type == "bool" || floating_type(type) ||
         (integer_type(type) && !integer_parameter_type(type));
}

// Width in bits of a canonical fixed-width integer type (i8..u64).
int integer_bits(const std::string& type) {
  return std::stoi(type.substr(1));
}

// [dcl.init.list]/7 by type alone: whether every value of the source type is
// representable in the target type without a narrowing conversion.
bool non_narrowing(const std::string& source, const std::string& target) {
  if (source == target) return true;
  const auto base = unscoped_enum_base(source);
  if (!base.empty()) return non_narrowing(base, target);
  if (target == "bool" || !arithmetic_scalar(source) || !arithmetic_scalar(target)) return false;
  if (floating_type(source) || floating_type(target))
    return source == "f32" && target == "f64";
  if (source == "bool") return true;
  const bool source_signed = signed_integer_type(source);
  const bool target_signed = signed_integer_type(target);
  if (source_signed && !target_signed) return false;
  if (source_signed == target_signed) return integer_bits(target) >= integer_bits(source);
  return integer_bits(target) > integer_bits(source);
}
}

ArgumentRank overload_rank(const std::string& source, const Parameter& target) {
  if (source == target.type) return ArgumentRank::exact;
  if (!target.cpp_alias.empty() || !arithmetic_scalar(target.type)) return ArgumentRank::unavailable;
  const auto base = unscoped_enum_base(source);
  if (!base.empty()) {
    // A fixed-base enum prefers its base over the promoted base, then
    // follows the ordinary integral promotion and conversion rules.
    if (target.type == base) return ArgumentRank::enum_base;
    return overload_rank(base, target);
  }
  if (!arithmetic_scalar(source)) return ArgumentRank::unavailable;
  // The width of int comes from the selected data model. long and long
  // long aliases resolve to fixed-width types before ranking.
  if (target.type == cpp_int_type() && promotes_to_int(source))
    return ArgumentRank::promotion;
  if (source == "f32" && target.type == "f64") return ArgumentRank::promotion;
  return ArgumentRank::conversion;
}

std::string copy_argument_context(const Expression& argument, const std::string& target) {
  // A scalar argument retains its literal type until copy-initialization.
  // Aggregate literals and other contextual expressions still need the
  // parameter's type when it is known.
  if (argument.kind == "literal" && integer_type(target) && !integer_parameter_type(target)) return {};
  return target;
}

Expression convert_overload_argument(Expression argument, const std::string& target) {
  lower_unscoped_enum(argument, target);
  if (argument.type == target) return argument;
  if (target == "bool") {
    Expression zero{floating_type(argument.type) ? "floating-literal" : "literal", "0", {}, argument.type};
    Expression comparison{"binary", "!=", {}, "bool"};
    comparison.arguments.push_back(std::move(argument));
    comparison.arguments.push_back(std::move(zero));
    return comparison;
  }
  if (argument.type == "bool") {
    // bool promotes to int with the value 0 or 1 ([conv.prom]/6).
    const auto promoted = cpp_int_type();
    Expression choice{"select", "", {}, promoted};
    choice.arguments.push_back(std::move(argument));
    choice.arguments.push_back(Expression{"literal", "1", {}, promoted});
    choice.arguments.push_back(Expression{"literal", "0", {}, promoted});
    argument = std::move(choice);
    if (target == promoted) return argument;
  }
  // Integral, floating-integral and floating-point conversions all lower to
  // one numeric conversion. A floating value whose truncation is outside the
  // destination range has undefined behavior in C++ and traps in KIR output.
  Expression conversion{"convert", target, {}, target};
  conversion.arguments.push_back(std::move(argument));
  return conversion;
}

bool convert_implicitly(Expression& value, const std::string& target) {
  if (value.type == target) return true;
  if (target.empty() || overload_rank(value.type, Parameter{"", target}) == ArgumentRank::unavailable)
    return false;
  // Take ownership through a local so the caller's expression is replaced
  // rather than left moved-from.
  Expression source;
  std::swap(source, value);
  value = convert_overload_argument(std::move(source), target);
  return true;
}

bool convert_list_element(Expression& value, const std::string& target) {
  if (value.type == target) return true;
  if (target.empty() || (!non_narrowing(value.type, target) && !integral_constant_fits(value, target)))
    return false;
  return convert_implicitly(value, target);
}
}
