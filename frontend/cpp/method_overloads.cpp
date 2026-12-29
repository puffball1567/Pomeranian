// @koichiro
#include "method_overloads.hpp"
#include "overload_selection.hpp"
#include "rest_overloads.hpp"
#include "function_types.hpp"
#include "generic_method_receivers.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
std::vector<std::string> value_method_candidates(const std::string& name,
    const std::string& receiver_type, const checking::Scope& scope,
    const checking::Signatures& signatures, const std::string& extension_lookup) {
  bool known = false;
  std::vector<std::string> candidates;
  for (const auto& [target, signature] : signatures) {
    if (!signature.value_method || signature.class_getter || signature.class_setter || signature.parameters.empty()) continue;
    const auto& method_name = signature.value_method_name.empty() ? target : signature.value_method_name;
    const auto& lookup = signature.class_member || extension_lookup.empty() ? name : extension_lookup;
    if (method_name != lookup) continue;
    if (scope.count(name) && !signature.class_member) continue;
    known = true;
    if (method_receiver_matches(signature, receiver_type)) candidates.push_back(target);
  }
  if (candidates.empty())
    throw std::runtime_error(std::string(scope.count(name) ? "value method name is shadowed: " : known ? "value method receiver type mismatch: " : "unknown value method: ") + name);
  return candidates;
}

std::string select_value_method_call(Expression& call,
    const checking::Scope& scope, const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument) {
  const auto candidates = value_method_candidates(call.text, call.arguments.front().type, scope, signatures, call.method_lookup);
  if (candidates.size() > 1)
    for (const auto& target : candidates)
      if (!signatures.at(target).type_parameters.empty())
        throw std::runtime_error("generic method overload groups are not supported: " + call.text);
  for (const auto& target : candidates)
    if (signatures.at(target).rest_parameter)
      return select_rest_overload(call, candidates, signatures, check_argument);
  return select_fixed_overload(call, candidates, 1, signatures, check_argument, "value method");
}

std::string select_bound_value_method(const std::string& name,
    const std::string& receiver_type, const std::string& annotation,
    const checking::Scope& scope, const checking::Signatures& signatures,
    const std::string& extension_lookup) {
  const auto candidates = value_method_candidates(name, receiver_type, scope, signatures, extension_lookup);
  if (candidates.size() == 1) return candidates.front();
  for (const auto& target : candidates)
    if (!signatures.at(target).type_parameters.empty())
      throw std::runtime_error("generic method overload groups are not supported: " + name);
  if (annotation.empty()) throw std::runtime_error("overloaded bound value method requires a function type annotation: " + name);
  for (const auto& target : candidates) {
    const auto& signature = signatures.at(target);
    if (signature.rest_parameter) continue;
    std::vector<std::string> parameters;
    for (std::size_t i = 1; i < signature.parameters.size(); ++i)
      parameters.push_back(signature.parameters.at(i).type);
    if (function_type(parameters, signature.result) == annotation) return target;
  }
  throw std::runtime_error("bound value method annotation selects no overload: " + name);
}
}

// @spatial
// @initcheck
