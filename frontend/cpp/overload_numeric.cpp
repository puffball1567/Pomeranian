// @koichiro file
// @spatial file
// @initcheck file
#include "overload_numeric.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
bool arithmetic_scalar(const std::string& type) {
  return type == "bool" || floating_type(type) ||
         (integer_type(type) && !integer_parameter_type(type));
}
}

ArgumentRank overload_rank(const std::string& source, const Parameter& target) {
  if (source == target.type) return ArgumentRank::exact;
  if (!target.cpp_alias.empty() || !arithmetic_scalar(source) || !arithmetic_scalar(target.type))
    return ArgumentRank::unavailable;
  // int is 32 bits on each supported data model.
  if (target.type == "i32" && (source == "bool" || source == "i8" || source == "u8" ||
                               source == "i16" || source == "u16"))
    return ArgumentRank::promotion;
  if (source == "f32" && target.type == "f64") return ArgumentRank::promotion;
  return ArgumentRank::conversion;
}

Expression convert_overload_argument(Expression argument, const std::string& target) {
  if (argument.type == target) return argument;
  if (target == "bool") {
    Expression zero{floating_type(argument.type) ? "floating-literal" : "literal", "0", {}, argument.type};
    Expression comparison{"binary", "!=", {}, "bool"};
    comparison.arguments.push_back(std::move(argument));
    comparison.arguments.push_back(std::move(zero));
    return comparison;
  }
  if (argument.type == "bool") {
    Expression choice{"select", "", {}, "i32"};
    choice.arguments.push_back(std::move(argument));
    choice.arguments.push_back(Expression{"literal", "1", {}, "i32"});
    choice.arguments.push_back(Expression{"literal", "0", {}, "i32"});
    argument = std::move(choice);
    if (target == "i32") return argument;
  }
  // Rank all candidates before checking the selected conversion. Removing an
  // unsupported candidate earlier could silently select a different overload.
  if (floating_type(argument.type) && integer_type(target))
    throw std::runtime_error("floating-to-integer overload conversion requires tryInteger");
  Expression conversion{"convert", target, {}, target};
  conversion.arguments.push_back(std::move(argument));
  return conversion;
}
}
