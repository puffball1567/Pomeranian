// @koichiro file
// @spatial file
// @initcheck file
#include "class_inheritance.hpp"
#include <algorithm>
#include <stdexcept>

namespace source_frontend {
namespace {
struct ViewScope {
  std::set<std::string> constructed;
  std::map<std::string, Expression> views;
};

// A local base reference has a single, statically known dynamic type. Keep
// base member lookup until checking is complete, then devirtualize without
// materializing a sliced base object or copying the receiver at binding time.
struct ClassViews {
  std::map<std::string, std::string> bases, factories;
  std::map<std::string, std::map<std::string, std::string>> methods;
  std::map<std::string, std::string> members;

  void expression(Expression& e, const ViewScope& scope) const {
    if (e.kind == "name" && scope.views.count(e.text))
      throw std::runtime_error("base reference cannot escape a field read or method call");
    for (std::size_t i = 0; i < e.arguments.size(); ++i) {
      auto& arg = e.arguments.at(i);
      if (i == 0 && arg.kind == "name" && scope.views.count(arg.text)) {
        const auto& receiver = scope.views.at(arg.text);
        if (e.kind == "call" && members.count(e.text)) {
          const auto& member = members.at(e.text);
          if (!methods.count(receiver.type) || !methods.at(receiver.type).count(member))
            throw std::runtime_error("base method is unavailable on the derived class");
          e.text = methods.at(receiver.type).at(member);
        } else if (e.kind != "record-field") {
          throw std::runtime_error("base reference requires a field read or instance call");
        }
        arg = receiver;
      } else expression(arg, scope);
    }
  }

  void block(std::vector<Statement>& body, ViewScope scope, unsigned* decision_end = nullptr) const {
    bool has_views = false;
    const auto boundary = decision_end ? *decision_end : 0;
    for (std::size_t i = 0; i < body.size(); ++i) {
      auto& s = body.at(i);
      if (s.cpp_alias == "base") {
        if (s.value.kind != "name" || !scope.constructed.count(s.value.text) ||
            !bases.count(s.value.type) || bases.at(s.value.type) != s.type)
          throw std::runtime_error("CppRef requires a locally constructed direct derived class");
        scope.views.emplace(s.name, s.value);
        has_views = true;
        if (i < boundary) --*decision_end;
        continue;
      }
      expression(s.value, scope);
      expression(s.index, scope);
      for (auto& index : s.indices) expression(index, scope);
      for (auto& step : s.path) expression(step.index, scope);
      if ((s.kind == "let" || s.kind == "const") && s.value.kind == "call" &&
          factories.count(s.value.text) && factories.at(s.value.text) == s.type)
        scope.constructed.insert(s.name);
      if (!s.body.empty()) block(s.body, scope, &s.loop_body_start);
      if (!s.alternative.empty()) block(s.alternative, scope);
      for (auto& branch : s.cases) {
        expression(branch.value, scope);
        block(branch.body, scope);
      }
    }
    if (has_views) std::erase_if(body, [](const Statement& s) { return s.cpp_alias == "base"; });
  }
};
}

void lower_class_views(std::vector<Function>& functions) {
  ClassViews dispatch;
  for (const auto& fn : functions) {
    if (!fn.class_base_type.empty()) {
      dispatch.bases.emplace(fn.result_type, fn.class_base_type);
      dispatch.factories.emplace(fn.name, fn.result_type);
    }
    if (fn.class_member && fn.value_method && !fn.parameters.empty()) {
      dispatch.members.emplace(fn.name, fn.value_method_name);
      dispatch.methods[fn.parameters.front().type].emplace(fn.value_method_name, fn.name);
    }
  }
  for (const auto& fn : functions)
    if (dispatch.factories.count(fn.default_target))
      dispatch.factories.emplace(fn.name, fn.result_type);
  for (auto& fn : functions) dispatch.block(fn.body, {});
}
}
