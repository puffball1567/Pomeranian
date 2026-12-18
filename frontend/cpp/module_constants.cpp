// @koichiro
#include "module_constants.hpp"
#include "constant_intrinsics.hpp"
#include "constant_strings.hpp"
#include "constant_aggregates.hpp"
#include "checked_arithmetic.hpp"
#include "constant_bytes.hpp"
#include "constant_floating.hpp"
#include "constant_integer_operations.hpp"
#include "constant_integer_conversion.hpp"
#include "integer_alignment.hpp"
#include <map>
#include <stdexcept>

namespace source_frontend {
namespace {
void dependencies(const Expression& expression, const checking::Signatures& signatures,
                  std::vector<std::string>& names) {
  if (expression.kind == "name" || expression.kind == "class-static-reference") {
    const auto found = signatures.find(expression.text);
    if (found == signatures.end() || !found->second.global_constant)
      throw std::runtime_error("module constant requires a constant dependency: " + expression.text);
    names.push_back(expression.text);
    return;
  }
  bool tuple_method = expression.kind == "member-call" &&
      (expression.text == "toArray" || expression.text == "slice" || expression.text == "concat" ||
       expression.text == "toReversed" || expression.text == "withElement");
  if (tuple_method) {
    const auto& lookup = expression.method_lookup.empty() ? expression.text : expression.method_lookup;
    for (const auto& [target, signature] : signatures) {
      const auto& name = signature.value_method_name.empty() ? target : signature.value_method_name;
      if (signature.value_method && name == (signature.class_member ? expression.text : lookup)) tuple_method = false;
    }
  }
  const bool builtin = expression.kind == "call" &&
      (constant_floating_builtin(expression.text) || constant_builtin_name(expression.text) || constant_string_builtin(expression.text) || constant_aggregate_builtin(expression.text) || checked_arithmetic_name(expression.text) || constant_byte_builtin(expression.text) ||
       constant_integer_operation_builtin(expression.text) || !integer_alignment_operation(expression.text).empty()) &&
      !signatures.count(expression.text);
  if (!builtin && expression.kind == "call")
    throw std::runtime_error("module constant initializer cannot call a runtime function: " + expression.text);
  if (!builtin && !tuple_method && expression.kind != "literal" && expression.kind != "floating-literal" && expression.kind != "bit-cast" && expression.kind != "boolean" && expression.kind != "enum-member" &&
      expression.kind != "unary" && expression.kind != "binary" &&
      expression.kind != "convert" && expression.kind != "select" &&
      expression.kind != "string-literal" && expression.kind != "template-literal" && expression.kind != "array-index" &&
      expression.kind != "array-new" && expression.kind != "array-spread" &&
      expression.kind != "record-new" && expression.kind != "record-field" && expression.kind != "string-parse-integer" &&
      !constant_byte_kind(expression.kind) && !constant_integer_conversion_kind(expression.kind))
    throw std::runtime_error("unsupported module constant expression: " + expression.kind);
  for (const auto& argument : expression.arguments) dependencies(argument, signatures, names);
}
}
std::vector<std::string> module_constant_dependencies(const Expression& expression, const checking::Signatures& signatures) {
  std::vector<std::string> result;
  dependencies(expression, signatures, result);
  return result;
}
std::vector<std::string> module_constant_order(const checking::Signatures& signatures) {
  std::map<std::string, std::vector<std::string>> edges;
  for (const auto& [name, signature] : signatures) if (signature.global_constant)
    dependencies(signature.constant_value, signatures, edges[name]);
  std::map<std::string, unsigned> state;
  std::vector<std::string> result;
  for (const auto& [root, unused] : edges) {
    (void)unused;
    if (state[root] == 2) continue;
    // Iterative traversal bounds native stack use for long dependency chains.
    std::vector<std::pair<std::string, std::size_t>> work{{root, 0}};
    state[root] = 1;
    while (!work.empty()) {
      const auto name = work.back().first;
      auto& index = work.back().second;
      const auto& children = edges.at(name);
      if (index == children.size()) {
        state[name] = 2; result.push_back(name); work.pop_back();
        continue;
      }
      const auto child = children.at(index++);
      if (state[child] == 1) throw std::runtime_error("cyclic module constant: " + child);
      if (state[child] == 0) { state[child] = 1; work.emplace_back(child, 0); }
    }
  }
  return result;
}
}

// @spatial
// @initcheck
