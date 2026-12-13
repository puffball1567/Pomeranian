// @koichiro
#include "class_static_setters.hpp"
#include "class_static_methods.hpp"
#include "class_static_getters.hpp"
#include "value_writes.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
const std::string setter_prefix = "$class_set_static_";
std::string setter_target(const std::string& getter) {
  const std::string prefix = "$class_static_";
  if (getter.rfind(prefix, 0) != 0) throw std::runtime_error("invalid static property target");
  return setter_prefix + getter.substr(prefix.size());
}
}
void append_class_static_setter(std::vector<Token>& output, const std::string& name,
    const std::string& member, const std::vector<Token>& parameters,
    const std::vector<Token>& body, std::size_t offset) {
  const auto emit = [&](const std::string& text) { output.push_back(Token{text, offset}); };
  emit("$class-static-setter"); emit(member); emit("function");
  emit(setter_target(class_static_target(name, member)));
  output.insert(output.end(), parameters.begin(), parameters.end());
  emit(":"); emit("void"); output.insert(output.end(), body.begin(), body.end());
}
void check_class_static_accessor_pairs(const checking::Signatures& signatures) {
  for (const auto& [name, setter] : signatures) {
    if (name.rfind(setter_prefix, 0) != 0) continue;
    if (setter.parameters.size() != 1 || setter.result != "void" || setter.rest_parameter)
      throw std::runtime_error("invalid static class setter signature");
    const auto target = "$class_static_" + name.substr(setter_prefix.size());
    const auto getter = signatures.find(target);
    if (getter != signatures.end() && (!getter->second.class_static_getter ||
        !getter->second.parameters.empty() || getter->second.result != setter.parameters.front().type))
      throw std::runtime_error("static getter/setter property types must match: " + setter.value_method_name);
  }
}
void lower_class_static_write(Statement& statement, const checking::Scope& scope,
    const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument) {
  if (statement.kind != "class-static-write") return;
  const auto reference = statement.index;
  check_class_static_qualifier(reference, scope, signatures);
  const auto target = setter_target(reference.text);
  const auto setter = signatures.find(target);
  if (setter == signatures.end() || setter->second.parameters.size() != 1 || setter->second.result != "void")
    throw std::runtime_error("static property has no writable setter: " + reference.text);
  const auto& type = setter->second.parameters.front().type;
  const auto operation = statement.operation;
  const bool logical = operation == "||" || operation == "&&" || operation == "??";
  if (!operation.empty()) {
    const auto getter = signatures.find(reference.text);
    if (getter == signatures.end() || !getter->second.class_static_getter)
      throw std::runtime_error("static property update requires a readable getter: " + reference.text);
    if (!logical) {
      const bool shift = operation == "<<" || operation == ">>";
      check_argument(statement.value, shift ? "" : type);
      check_value_update(statement, type);
      Expression operand{"checked-value", "", {}, statement.value.type};
      operand.arguments.push_back(std::move(statement.value));
      statement.value = Expression{"binary", operation, {reference, std::move(operand)}};
    }
  }
  Statement block;
  block.kind = "block";
  if (logical) {
    auto& condition = block.body.emplace_back();
    condition.kind = "if";
    condition.value = operation == "||" ? Expression{"unary", "!", {reference}} : reference;
    if (operation == "??") condition.value = Expression{"binary", "==", {reference, Expression{"function-nil", "", {}}}};
  }
  auto& calls = logical ? block.body.front().body : block.body;
  auto& call = calls.emplace_back();
  call.kind = "discard";
  call.value = Expression{"call", target, {}};
  call.value.arguments.push_back(std::move(statement.value));
  statement = std::move(block);
}
}
// @spatial
// @initcheck
// @koichiro
