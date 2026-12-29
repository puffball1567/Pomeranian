#include "optional_known_calls.hpp"
#include "function_overloads.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool lower_optional_known_call(Expression& expression, const checking::Scope& scope,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument) {
  if (expression.kind != "optional-call" || expression.resolved_target || expression.arguments.empty()) return false;
  const auto& callee = expression.arguments.front();
  if (!callee.type_arguments.empty()) return false;
  const bool qualified = callee.kind == "class-static-reference";
  if (!qualified && callee.kind != "name") return false;
  auto name = callee.text;
  if (!qualified) {
    const auto binding = scope.find(name);
    if (binding != scope.end()) {
      // Default provenance belongs to initialized immutable function identity,
      // not to arbitrary pointers, mutable bindings or captured environments.
      const auto& value = binding->second;
      if (!value.constant || !value.initialized || value.default_target.empty() ||
          !value.capture_target.empty()) return false;
      name = value.default_target;
    }
  }
  auto candidates = function_overload_candidates(name, signatures);
  const auto declared = signatures.find(name);
  if (candidates.empty()) {
    if (declared == signatures.end() || declared->second.global_constant ||
        declared->second.class_static_getter || declared->second.value_method ||
        !declared->second.type_parameters.empty()) return false;
    if (!qualified && !has_default_parameters(declared->second.parameters)) return false;
    candidates.push_back(name);
  }
  for (const auto& target : candidates)
    if (signatures.at(target).rest_parameter)
      throw std::runtime_error("known optional calls require a fixed parameter list");
  Expression call{"call", name, {expression.arguments.begin() + 1, expression.arguments.end()}};
  const auto selected = select_fixed_overload(call, candidates, 0, signatures,
      check_argument, "optional function overload");
  const auto& formal = signatures.at(selected).parameters;
  auto required = formal.size();
  while (required > 0 && !formal.at(required - 1).default_value.kind.empty()) --required;
  const auto arity = call.arguments.size();
  if (arity < required || arity > formal.size())
    throw std::runtime_error("known optional call argument count mismatch: " + name);
  const auto target = arity == formal.size() ? selected : default_adapter_name(selected, arity);
  if (!signatures.count(target)) throw std::runtime_error("missing optional-call default adapter");
  // Defaults execute inside the existing adapter after supplied arguments.
  // The ordinary name/reference checker still validates the callable shape,
  // ownership restrictions and all remaining argument contexts exactly once.
  expression.arguments = std::move(call.arguments);
  expression.arguments.insert(expression.arguments.begin(), Expression{"name", target, {}});
  expression.resolved_target = true;
  return true;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
