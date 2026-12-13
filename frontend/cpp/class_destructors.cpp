// @koichiro file
// @spatial file
// @initcheck file
#include "class_inheritance.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
// Class identity is still available here, before structural record lowering.
// Only a successful local construction establishes a cleanup obligation.
struct ScopedClasses {
  std::map<std::string, std::string> destructors;
  std::set<std::string> factories;
  std::set<std::string> readers;

  void reject_embedded(const std::string& type) const {
    for (const auto& item : destructors)
      if (type.find(item.first) != std::string::npos)
        throw std::runtime_error("class with destructor requires independent local storage");
  }

  void expression(const Expression& e, bool receiver = false, bool construction = false) const {
    if (destructors.count(e.type)) {
      const bool direct = e.kind == "call" && factories.count(e.text);
      if (!(receiver && e.kind == "name") && !(construction && (direct || e.kind == "class-new")))
        throw std::runtime_error("class with destructor cannot be copied, transferred or used as a temporary");
    } else reject_embedded(e.type);
    const bool read = e.kind == "record-field" || (e.kind == "call" && readers.count(e.text));
    for (std::size_t i = 0; i < e.arguments.size(); ++i)
      expression(e.arguments.at(i), read && i == 0);
  }

  void block(std::vector<Statement>& body, bool factory, unsigned* decision_end = nullptr) const {
    std::vector<Statement> lowered;
    const auto boundary = decision_end ? *decision_end : 0;
    for (std::size_t i = 0; i < body.size(); ++i) {
      auto& s = body.at(i);
      const bool scoped = destructors.count(s.type) != 0;
      const bool local = scoped && (s.kind == "let" || s.kind == "const");
      if (local && (s.value.kind != "call" || !factories.count(s.value.text)))
        throw std::runtime_error("class with destructor requires a direct new initializer");
      if (scoped && !local && s.kind != "value-set" && s.kind != "value-update")
        throw std::runtime_error("cannot replace a class with a destructor");
      if (!scoped) reject_embedded(s.type);
      expression(s.value, false, local || (factory && s.kind == "return"));
      expression(s.index);
      for (const auto& index : s.indices) expression(index);
      for (const auto& step : s.path) expression(step.index);
      block(s.body, factory, &s.loop_body_start);
      block(s.alternative, factory);
      for (auto& branch : s.cases) {
        expression(branch.value);
        block(branch.body, factory);
      }
      lowered.push_back(std::move(s));
      if (!local) continue;
      const auto& variable = lowered.back();
      Statement cleanup;
      cleanup.kind = "destructor";
      cleanup.value = Expression{"call", destructors.at(variable.type),
                                 {Expression{"name", variable.name, {}, variable.type}}, "void"};
      lowered.push_back(std::move(cleanup));
      if (i < boundary) ++*decision_end;
    }
    body = std::move(lowered);
  }
};
}

void lower_class_destructors(std::vector<Function>& functions) {
  ScopedClasses classes;
  for (const auto& fn : functions) {
    if (!fn.class_member || fn.value_method_name != "$destructor") continue;
    if (fn.throws_source_error || fn.parameters.size() != 1 || fn.result_type != "void")
      throw std::runtime_error("destructor requires a nonthrowing instance body");
    const auto& type = fn.parameters.front().type;
    for (const auto& field : record_fields(type))
      if (!native_aggregate_scalar(field.second))
        throw std::runtime_error("class with destructor requires scalar fields");
    classes.destructors.emplace(type, fn.name);
  }
  if (classes.destructors.empty()) return;
  for (const auto& fn : functions) {
    const auto& name = fn.function_overload_name.empty() ? fn.name : fn.function_overload_name;
    if (classes.destructors.count(fn.result_type) && class_type_name(fn.result_type) &&
        name == "$class_" + fn.result_type.substr(6, fn.result_type.find(':', 6) - 6))
      classes.factories.insert(fn.name);
    if (fn.class_member && fn.value_method && !fn.class_setter && !fn.parameters.empty() &&
        classes.destructors.count(fn.parameters.front().type))
      classes.readers.insert(fn.name);
  }
  for (const auto& fn : functions) {
    if (classes.factories.count(fn.default_target)) classes.factories.insert(fn.name);
    if (classes.readers.count(fn.default_target)) classes.readers.insert(fn.name);
  }
  for (auto& fn : functions) {
    const bool factory = classes.factories.count(fn.name);
    if (!factory) classes.reject_embedded(fn.result_type);
    for (std::size_t i = 0; i < fn.parameters.size(); ++i)
      if (i != 0 || !classes.readers.count(fn.name)) classes.reject_embedded(fn.parameters.at(i).type);
    classes.expression(fn.constant_value);
    classes.block(fn.body, factory);
  }
}

// Compose the checked, nonthrowing cleanup bodies at the existing guard
// target. Returns in the derived body still run base cleanup. Only the
// scalar base fields are visible once derived destruction has completed.
void chain_class_destructors(std::vector<Function>& functions) {
  std::map<std::string, std::string> bases, cleanup;
  for (const auto& fn : functions) {
    if (!fn.class_base_type.empty()) bases.emplace(fn.result_type, fn.class_base_type);
    if (fn.class_member && fn.value_method_name == "$destructor")
      cleanup.emplace(fn.parameters.at(0).type, fn.name);
  }
  std::vector<Function> wrappers;
  for (auto& fn : functions) {
    if (!fn.class_member || fn.value_method_name != "$destructor") continue;
    const auto& parameter = fn.parameters.at(0);
    if (!bases.count(parameter.type)) continue;
    const auto& base = bases.at(parameter.type);
    if (!cleanup.count(base)) continue;
    Function wrapper;
    wrapper.name = fn.name;
    wrapper.parameters = fn.parameters;
    wrapper.result_type = "void";
    fn.name += "$body";
    Expression receiver{"name", parameter.name, {}, parameter.type};
    if (!fn.body.empty()) {
      Statement child;
      child.kind = "discard";
      child.value = Expression{"call", fn.name, {receiver}, "void"};
      wrapper.body.push_back(std::move(child));
    }
    Expression projection{"class-new", "", {}, base};
    for (const auto& [field, type] : record_fields(base)) {
      projection.fields.push_back(field);
      projection.arguments.push_back(Expression{"record-field", field, {receiver}, type});
    }
    Statement parent;
    parent.kind = "discard";
    parent.value = Expression{"call", cleanup.at(base), {std::move(projection)}, "void"};
    wrapper.body.push_back(std::move(parent));
    wrappers.push_back(std::move(wrapper));
  }
  for (auto& wrapper : wrappers) functions.push_back(std::move(wrapper));
}
}
