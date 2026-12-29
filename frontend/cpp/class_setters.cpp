// @koichiro
#include "class_setters.hpp"
#include "overload_numeric.hpp"
#include "classes.hpp"
#include "generic_copy_values.hpp"
#include "value_writes.hpp"
#include "owned_class_setters.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
void rewrite_returns(std::vector<Statement>& body, bool replacement) {
  for (auto& statement : body) {
    if (statement.kind == "assign" && statement.name == "this")
      throw std::runtime_error("class setter receiver cannot be rebound explicitly");
    if ((statement.kind == "let" || statement.kind == "const" || statement.kind == "try") && statement.name == "this")
      throw std::runtime_error("class setter receiver cannot be shadowed");
    if (statement.kind == "return") {
      if (!statement.value.kind.empty()) throw std::runtime_error("class setter cannot return a value");
      if (replacement) statement.value = Expression{"name", "this", {}};
    }
    rewrite_returns(statement.body, replacement); rewrite_returns(statement.alternative, replacement);
    for (auto& branch : statement.cases) rewrite_returns(branch.body, replacement);
  }
}
}
void lower_class_setter_body(Function& function) {
  if (!function.class_setter || function.parameters.size() != 2 ||
      function.parameters.front().name != "this" || function.rest_parameter ||
      !function.type_parameters.empty() || !function.parameters.back().default_value.kind.empty())
    throw std::runtime_error("class setter requires exactly one nondefault, nonrest value parameter");
  const bool borrowed = owned_class_setter_receiver(function.parameters.front().type);
  if (!borrowed && !generic_copy_value_type(class_storage_type(function.parameters.front().type)))
    throw std::runtime_error("class setter receiver requires copyable value storage");
  rewrite_returns(function.body, !borrowed);
  if (borrowed) function.result_type = "void";
  else if (falls_through(function.body)) {
    Statement result; result.kind = "return"; result.value = Expression{"name", "this", {}};
    function.body.push_back(std::move(result));
  }
}
void check_class_accessor_pairs(const checking::Signatures& signatures) {
  for (const auto& [target, setter] : signatures) {
    if (!setter.class_setter) continue;
    if (setter.parameters.size() != 2 || setter.result !=
        (owned_class_setter_receiver(setter.parameters.front().type) ? "void" : setter.parameters.front().type))
      throw std::runtime_error("invalid class setter replacement signature");
    for (const auto& [name, getter] : signatures)
      if (getter.class_getter && getter.value_method_name == setter.value_method_name &&
          !getter.parameters.empty() && getter.parameters.front().type == setter.parameters.front().type &&
          getter.result != setter.parameters.back().type)
        throw std::runtime_error("class getter/setter property types must match: " + setter.value_method_name);
  }
}
bool lower_class_setter_write(Statement& statement, const checking::Binding& binding,
    const checking::Signatures& signatures,
    std::size_t& ordinal,
    const std::function<void(Expression&, const std::string&)>& check_argument) {
  if (!class_type_name(binding.type) || statement.path.empty() || statement.path.front().field.empty()) return false;
  for (const auto& [target, signature] : signatures) {
    if (!signature.class_setter || signature.parameters.size() != 2 ||
        signature.parameters.front().type != binding.type || signature.value_method_name != statement.path.front().field) continue;
    if (statement.path.size() != 1)
      throw std::runtime_error("class setter requires direct assignment to a mutable class binding");
    const auto& property_type = signature.parameters.back().type;
    if (statement.kind == "value-update") {
      // Preserve the ordinary field-update rules, including wide shift counts
      // and contextual increment units. The computed property is read once.
      const bool shift = statement.operation == "<<" || statement.operation == ">>";
      check_argument(statement.value, shift ? "" : property_type);
      check_value_update(statement, property_type);
      Expression receiver{"checked-value", "", {}, binding.type};
      receiver.arguments.push_back(Expression{"name", binding.symbol, {}, binding.type});
      Expression read{"record-field", statement.path.front().field, {std::move(receiver)}};
      Expression operand{"checked-value", "", {}, statement.value.type};
      operand.arguments.push_back(std::move(statement.value));
      statement.value = Expression{"binary", statement.operation, {std::move(read), std::move(operand)}};
    }
    check_argument(statement.value,property_type);
    // The assigned value copy-initializes the setter parameter.
    if (signature.parameters.back().cpp_alias.empty())
      convert_implicitly(statement.value, signature.parameters.back().type);
    if (statement.value.type != signature.parameters.back().type)
      throw std::runtime_error("class setter argument type mismatch for " + statement.path.front().field + ": got " + statement.value.type + ", expected " + signature.parameters.back().type);
    if (owned_class_setter_receiver(binding.type)) {
      finish_owned_class_setter_write(statement,binding,target,ordinal,check_argument);
      return true;
    }
    Expression receiver{"checked-value", "", {}, binding.type};
    receiver.arguments.push_back(Expression{"name",binding.symbol,{},binding.type});
    Expression rhs{"checked-value", "", {}, statement.value.type};
    rhs.arguments.push_back(std::move(statement.value));
    Expression call{"call",target,{std::move(receiver),std::move(rhs)},signature.result};
    check_argument(call,signature.result);
    statement.kind = "assign"; statement.name = binding.symbol; statement.type = binding.type;
    statement.path.clear(); statement.operation.clear(); statement.value = std::move(call);
    return true;
  }
  return false;
}
}
// @spatial
// @initcheck
