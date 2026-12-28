// @koichiro file
// @spatial file
// @initcheck file
#include "integer_promotion.hpp"
#include "integer_literals.hpp"
#include "module_constants.hpp"
#include "native_enums.hpp"
#include "overload_numeric.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include <algorithm>
#include <stdexcept>
#include <string>
#include <string_view>
#include <utility>

namespace source_frontend {
bool promotes_to_int(const std::string& type) {
  // [conv.prom]/1 and /6: bool and integer types narrower than int promote
  // to int, which represents all of their values.
  if (type == "bool") return true;
  if (!integer_type(type) || integer_parameter_type(type)) return false;
  return std::stoul(type.substr(1)) < integer_data_model().int_bits;
}

std::string promoted_int_type() { return "i" + std::to_string(integer_data_model().int_bits); }
std::string promoted_unsigned_int_type() { return "u" + std::to_string(integer_data_model().int_bits); }
std::string long_long_type(bool is_unsigned) {
  return (is_unsigned ? "u" : "i") + std::to_string(integer_data_model().long_long_bits);
}

std::string cpp_int_type() { return promoted_int_type(); }

namespace {
bool concrete_integer(const std::string& type) {
  return integer_type(type) && !integer_parameter_type(type);
}

bool comparison(const std::string& op) {
  return op == "==" || op == "!=" || op == "<" || op == "<=" || op == ">" || op == ">=";
}

std::string promoted_type(const Expression& value) {
  auto type = unscoped_enum_base(value.type);
  if (type.empty()) type = value.type;
  if (type != "bool" && !concrete_integer(type)) return {};
  return promotes_to_int(type) ? promoted_int_type() : type;
}

// [expr.arith.conv]/1.5 after promotion. Fixed-width types of equal width
// share a rank here; the wider long long type represents every unsigned
// int value, but not every unsigned long long value.
std::string common_type(const std::string& left, const std::string& right) {
  const auto wide_unsigned = long_long_type(true), wide_signed = long_long_type(false);
  if (left == wide_unsigned || right == wide_unsigned) return wide_unsigned;
  if (left == wide_signed || right == wide_signed) return wide_signed;
  if (left == promoted_unsigned_int_type() || right == promoted_unsigned_int_type()) return promoted_unsigned_int_type();
  return promoted_int_type();
}

void convert_operand(Expression& value, const std::string& target) {
  if (value.type == target) return;
  if (native_enum_type(value.type)) {
    lower_unscoped_enum(value, target);
    return;
  }
  if (value.kind == "literal" && literal_fits(value.text, target)) {
    // The usual arithmetic conversions preserve a nonnegative literal's
    // value in the common type. Keep it a literal for constant folding.
    value.type = target;
    return;
  }
  if (value.type == "bool") {
    // [conv.prom]/6: false becomes 0 and true becomes 1.
    Expression choice{"select", "", {}, target};
    choice.arguments.emplace_back();
    std::swap(value, choice.arguments.front());
    choice.arguments.push_back(Expression{"literal", "1", {}, target});
    choice.arguments.push_back(Expression{"literal", "0", {}, target});
    std::swap(value, choice);
    return;
  }
  Expression conversion{"convert", target, {}, target};
  conversion.arguments.emplace_back();
  std::swap(value, conversion.arguments.front());
  std::swap(value, conversion);
}
}

void convert_conditional_arithmetic(Expression& left, Expression& right, const std::string& expected) {
  // A typed value context can give unsuffixed decimal literals their width
  // when both arms fit without a conversion of a computed value. Inferred
  // conditionals and mixed typed operands still use the C++ common type.
  if (concrete_integer(expected)) {
    const auto accepts_context = [&](const Expression& arm) {
      return arm.type == expected || (arm.kind == "literal" && arm.literal_category.empty() &&
          signed_integer_type(arm.type) && literal_fits(arm.text, expected));
    };
    if (accepts_context(left) && accepts_context(right)) {
      left.type = expected;
      right.type = expected;
      return;
    }
  }
  if (left.type == right.type) return;
  if (native_enum_type(left.type) && native_enum_type(right.type)) return;
  const auto left_integer = promoted_type(left);
  const auto right_integer = promoted_type(right);
  if (!left_integer.empty() && !right_integer.empty()) {
    const auto target = common_type(left_integer, right_integer);
    convert_operand(left, target);
    convert_operand(right, target);
    return;
  }
  const bool left_float = floating_type(left.type);
  const bool right_float = floating_type(right.type);
  if ((left_float && (right_float || !right_integer.empty())) ||
      (right_float && !left_integer.empty())) {
    const auto target = left.type == "f64" || right.type == "f64" ? "f64" : "f32";
    convert_implicitly(left, target);
    convert_implicitly(right, target);
  }
}

void promote_integer_unary(Expression& expression) {
  if (expression.arguments.size() != 1 || expression.text == "!") {
    if (expression.arguments.size() == 1 && !unscoped_enum_base(expression.arguments.front().type).empty())
      convert_operand(expression.arguments.front(), "bool");
    return;
  }
  auto& value = expression.arguments.front();
  // [expr.unary.op]/7-10: +, - and ~ apply the integral promotions.
  const auto target = promoted_type(value);
  if (!target.empty()) convert_operand(value, target);
}

void promote_integer_operands(Expression& expression) {
  auto& left = expression.arguments.at(0);
  auto& right = expression.arguments.at(1);
  const bool left_enum = native_enum_type(left.type);
  const bool right_enum = native_enum_type(right.type);
  const auto& op = expression.text;
  if (op == "&&" || op == "||") {
    if (left_enum) lower_unscoped_enum(left, "bool");
    if (right_enum) lower_unscoped_enum(right, "bool");
    return;
  }
  if (left_enum && right_enum) {
    // Keep comparisons nominal and reject arithmetic across enum identities.
    if (left.type != right.type || comparison(op)) return;
  }
  // Two booleans compare equal or unequal exactly as their promoted values.
  if (left.type == "bool" && right.type == "bool" && (op == "==" || op == "!=")) return;
  auto a = promoted_type(left);
  auto b = promoted_type(right);
  if (a.empty() || b.empty()) return;
  if (op == "<<" || op == ">>") {
    // [expr.shift]/1: each operand is promoted independently and the result
    // has the promoted left operand type.
    convert_operand(left, a);
    convert_operand(right, b);
    return;
  }
  const auto target = common_type(a, b);
  convert_operand(left, target);
  convert_operand(right, target);
}

void promote_enum_unary(Expression& expression) { promote_integer_unary(expression); }

namespace {
bool closed_integer_constant(const Expression& e) {
  if (e.type != "bool" && !concrete_integer(e.type)) return false;
  if (e.kind == "boolean" || e.kind == "literal" || e.kind == "typed-constant") return true;
  if (e.kind != "convert" && e.kind != "unary" && e.kind != "binary" && e.kind != "select") return false;
  return std::ranges::all_of(e.arguments, closed_integer_constant);
}
}

void diagnose_constant_integer_operation(const Expression& expression) {
  if (expression.kind == "binary" && (expression.text == "<<" || expression.text == ">>") &&
      expression.arguments.size() == 2 && concrete_integer(expression.type) &&
      closed_integer_constant(expression.arguments.at(1))) {
    // A constant count that is negative or not less than the promoted
    // width makes every evaluation undefined ([expr.shift]/1).
    const auto count = fold_module_constant(expression.arguments.at(1));
    const auto width = std::stoul(expression.type.substr(1));
    if (count.text.starts_with("-"))
      throw std::runtime_error(std::string(constant_undefined_behavior_prefix) + "shift count is negative");
    if (count.text.size() > 3 || std::stoul(count.text) >= width)
      throw std::runtime_error(std::string(constant_undefined_behavior_prefix) + "shift count " + count.text +
                               " is not less than the width of " + expression.type);
  }
  if (!closed_integer_constant(expression)) return;
  try {
    (void)fold_module_constant(expression);
  } catch (const std::runtime_error& error) {
    // An overflowing operation or invalid shift on constants has no valid
    // execution. Division by a constant zero keeps its runtime trap, and
    // other folding failures are left to the runtime path.
    const std::string_view message = error.what();
    if (message.starts_with(constant_undefined_behavior_prefix) &&
        message.find("division by zero") == std::string_view::npos) throw;
  }
}

void convert_compound_result(Expression& value, const std::string& target) {
  if (value.type == target || native_enum_type(target)) return;
  if (target == "bool" && concrete_integer(value.type)) {
    // [conv.bool]: a nonzero integer result converts to true.
    Expression test{"binary", "!=", {}, "bool"};
    test.arguments.emplace_back();
    std::swap(value, test.arguments.front());
    test.arguments.push_back(Expression{"literal", "0", {}, test.arguments.front().type});
    std::swap(value, test);
    return;
  }
  if (concrete_integer(target) && (concrete_integer(value.type) || value.type == "bool"))
    convert_operand(value, target);
}

void convert_compound_update_operand(Expression& value, const std::string& element, const std::string& op) {
  if ((op == "<<" || op == ">>") && concrete_integer(element) && concrete_integer(value.type)) {
    // Diagnose E1 op= E2 as E1 op E2 on the promoted element.
    const auto promoted = promoted_type(Expression{"", "", {}, element});
    diagnose_constant_integer_operation(Expression{"binary", op, {Expression{"", "", {}, promoted}, value}, promoted});
  }
  if (value.type == element || op == "<<" || op == ">>") return;
  const auto a = promoted_type(Expression{"", "", {}, element});
  const auto b = promoted_type(value);
  if (a.empty() || b.empty() || native_enum_type(element)) return;
  const auto operation = common_type(a, b);
  // The element is updated at its own width. Converting the operand first
  // gives the C++ result whenever the operation type is the element type,
  // and for modular operations whose result is truncated to the element.
  const bool exact = operation == element || op == "&" || op == "|" || op == "^" ||
      ((op == "+" || op == "-" || op == "*") && (promotes_to_int(element) || unsigned_integer_type(element)));
  if (!exact)
    throw std::runtime_error("compound update computes in " + operation + " but stores " + element +
                             "; convert the operand or write the assignment explicitly");
  convert_operand(value, element);
}

void convert_module_constant_initializer(Expression& value, const std::string& target) {
  // [dcl.init]/17.9: copy-initialization of an integer from an integer
  // expression applies an integral conversion ([conv.integral]).
  if (value.type != target && concrete_integer(target) && concrete_integer(value.type))
    convert_operand(value, target);
  // [conv.fpint]/2: an integer initializer of a floating constant is
  // evaluated with its own type and only the result is converted.
  else if (value.type != target && floating_type(target) && concrete_integer(value.type))
    convert_implicitly(value, target);
}
}
