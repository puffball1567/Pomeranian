// @koichiro file
// @spatial
// @initcheck
#include "integer_comparison.hpp"
#include "constant_integer_result.hpp"
#include <compare>
#include <stdexcept>

namespace source_frontend {
bool integer_comparison_name(const std::string& name) {
  return name == "cmpEqual" || name == "cmpNotEqual" || name == "cmpLess" ||
         name == "cmpLessEqual" || name == "cmpGreater" || name == "cmpGreaterEqual";
}

void check_integer_comparison(Expression& value) {
  if (value.kind == "integer-in-range") {
    if (value.type_arguments.size() != 1 || !integer_type(value.type_arguments.front()) ||
        value.arguments.size() != 1 || !integer_type(value.arguments.front().type))
      throw std::runtime_error("fitsInteger requires one integer target and one integer operand");
    value.text.clear();
  } else if (!value.type_arguments.empty() || value.arguments.size() != 2 ||
             !integer_type(value.arguments[0].type) || !integer_type(value.arguments[1].type)) {
    throw std::runtime_error("integer comparison requires two integer operands and no type arguments");
  }
  value.type = "bool";
}

Expression fold_integer_comparison(const Expression& value) {
  using namespace constant_integer;
  const auto& left = value.arguments.at(0);
  const auto& right = value.arguments.at(1);
  const auto a = literal_bits(left.text, left.type);
  const auto b = literal_bits(right.text, right.type);
  // Sign extension preserves the order within each sign group, including INT64_MIN.
  const auto order = negative(a, left.type) != negative(b, right.type)
      ? negative(a, left.type) ? std::strong_ordering::less : std::strong_ordering::greater
      : extended(a, left.type) <=> extended(b, right.type);
  if (value.text == "cmpEqual") return boolean_literal(order == 0);
  if (value.text == "cmpNotEqual") return boolean_literal(order != 0);
  if (value.text == "cmpLess") return boolean_literal(order < 0);
  if (value.text == "cmpLessEqual") return boolean_literal(order <= 0);
  if (value.text == "cmpGreater") return boolean_literal(order > 0);
  if (value.text == "cmpGreaterEqual") return boolean_literal(order >= 0);
  throw std::runtime_error("unknown integer comparison");
}
}
