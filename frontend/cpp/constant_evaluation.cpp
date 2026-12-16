// @koichiro
#include "module_constants.hpp"
#include "constant_integer.hpp"
#include "constant_intrinsics.hpp"
#include "constant_strings.hpp"
#include "constant_aggregates.hpp"
#include "constant_tuples.hpp"
#include "constant_floating.hpp"
#include "constant_checked.hpp"
#include "constant_bytes.hpp"
#include "constant_integer_operations.hpp"
#include "constant_integer_alignment.hpp"
#include "constant_integer_conversion.hpp"
#include <cstdint>
#include <limits>
#include <stdexcept>

#include "integer_comparison.hpp"

namespace source_frontend {
namespace {
using namespace constant_integer;
Bits evaluate(const Expression& expression) {
  if (expression.kind == "enum-member")
    throw std::runtime_error("module constant evaluation of native enum values requires staticAssert or a runtime expression");
  const auto& type = expression.type;
  const auto limit = mask(type);
  if (expression.kind == "boolean") return expression.text == "true" ? 1 : 0;
  if (expression.kind == "literal" || expression.kind == "typed-constant")
    return literal_bits(expression.text, type);
  if (constant_intrinsic_kind(expression.kind)) {
    std::vector<Bits> values;
    for (const auto& argument : expression.arguments) values.push_back(evaluate(argument));
    return evaluate_constant_intrinsic(expression, values);
  }
  const auto& first = expression.arguments.at(0);
  const auto left = evaluate(first);
  if (expression.kind == "select") return evaluate(expression.arguments.at(left != 0 ? 1 : 2));
  if (expression.kind == "convert") return extended(left, first.type) & limit;
  const auto& op = expression.text;
  if (expression.kind == "unary") {
    if (op == "+") return left;
    if (op == "-") return (Bits(0) - left) & limit;
    if (op == "~") return ~left & limit;
    if (op == "!") return left == 0;
  }
  if (expression.kind != "binary") throw std::runtime_error("invalid checked constant operation");
  // Type checking visits every branch; evaluation follows source laziness.
  if (op == "&&" && left == 0) return 0;
  if (op == "||" && left != 0) return 1;
  const auto& second = expression.arguments.at(1);
  const auto right = evaluate(second);
  if (op == "&&" || op == "||") return right != 0;
  if (op == "==") return left == right;
  if (op == "!=") return left != right;
  if (op == "<" || op == "<=" || op == ">" || op == ">=") {
    const bool less = first.type.front() == 'i'
        ? signed_value(left, first.type) < signed_value(right, second.type) : left < right;
    if (op == "<") return less;
    if (op == "<=") return less || left == right;
    if (op == ">") return !less && left != right;
    return !less;
  }
  if (op == "+") return (left + right) & limit;
  if (op == "-") return (left - right) & limit;
  if (op == "*") return (left * right) & limit;
  if (op == "&") return left & right;
  if (op == "|") return left | right;
  if (op == "^") return left ^ right;
  if (op == "/" || op == "%") return division(left, right, type, op == "%");
  if (op == "<<" || op == ">>") {
    if (negative(right, second.type)) throw std::runtime_error("module constant shift count is negative");
    const bool arithmetic = op == ">>" && negative(left, type);
    if (right >= width(type)) return arithmetic ? limit : 0;
    if (op == "<<") return (left << right) & limit;
    const auto fill = arithmetic && right != 0 ? limit ^ (limit >> right) : 0;
    return (left >> right) | fill;
  }
  throw std::runtime_error("unsupported checked constant operator: " + op);
}
}
Expression fold_module_constant(const Expression& expression) {
  if (expression.kind == "enum-member") return expression;
  // Type checking has already visited every branch. Fold only selected lazy
  // operands so invalid operations in an unevaluated branch remain dormant.
  if (expression.kind == "select") {
    const auto condition = fold_module_constant(expression.arguments.at(0));
    return fold_module_constant(expression.arguments.at(condition.text == "true" ? 1 : 2));
  }
  Expression folded = expression;
  folded.arguments.clear();
  for (const auto& argument : expression.arguments) {
    folded.arguments.push_back(fold_module_constant(argument));
    if (folded.arguments.size() == 1 && expression.kind == "binary" &&
        ((expression.text == "&&" && folded.arguments.front().text == "false") ||
         (expression.text == "||" && folded.arguments.front().text == "true"))) return folded.arguments.front();
  }
  if (constant_floating_operation(folded)) return fold_floating_constant(folded);
  if (constant_tuple_operation(folded.kind)) return fold_tuple_constant(folded);
  if (constant_checked_kind(folded.kind)) return fold_checked_constant(folded);
  if (constant_integer_operation_kind(folded.kind)) return fold_integer_operation_constant(folded);
  if (constant_integer_alignment_kind(folded.kind)) return fold_integer_alignment_constant(folded);
  if (folded.kind == "integer-compare") return fold_integer_comparison(folded);
  if (constant_integer_conversion_kind(folded.kind)) return fold_integer_conversion_constant(folded);
  if (constant_byte_kind(folded.kind)) return fold_byte_constant(folded);
  if (folded.kind.rfind("string-", 0) == 0) return fold_string_constant(folded);
  if (constant_aggregate_operation(folded)) return fold_aggregate_constant(folded);
  const auto value = evaluate(folded);
  if (expression.type == "bool") return Expression{"boolean", value ? "true" : "false", {}, "bool"};
  const auto text = expression.type.front() == 'i'
      ? std::to_string(signed_value(value, expression.type)) : std::to_string(value);
  return Expression{"literal", text, {}, expression.type};
}
}

// @spatial
// @initcheck
