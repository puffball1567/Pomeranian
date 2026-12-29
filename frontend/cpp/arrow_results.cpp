// @koichiro
#include "arrow_results.hpp"
#include "capture_environments.hpp"
#include "generic_records.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend::checking {
void infer_local_arrow_result(const std::string& target, Signatures& signatures) {
  auto& signature = signatures.at(target);
  if (!signature.result.empty()) return;
  if (!signature.inferred_arrow) throw std::runtime_error("cannot infer a recursive arrow result; specify its result type");

  Scope scope;
  for (std::size_t i = 0; i < signature.parameters.size(); ++i) {
    const auto& parameter = signature.parameters.at(i);
    if (parameter.type.empty())
      throw std::runtime_error("arrow parameters need a known callback type or explicit annotations");
    const bool capture = signature.captures.count(parameter.name) != 0 && !parameter.no_consume;
    Binding binding{parameter.type, capture, "parameter_" + std::to_string(i), true};
    binding.snapshot_only = signature.snapshot_only_captures.count(parameter.name) != 0;
    if (!scope.emplace(parameter.name, std::move(binding)).second)
      throw std::runtime_error("duplicate parameter: " + parameter.name);
  }
  install_captured_callables(scope, signature);
  for (const auto& shadow : signature.value_method_shadows)
    scope.emplace(shadow, Binding{"", false, "", false});

  const auto declaration = std::exchange(signature.inferred_arrow, std::nullopt);
  auto& arrow = declaration->get();
  auto checked = arrow.body;
  const auto& expected_result = arrow.result_type.empty() ? signature.contextual_arrow_result : arrow.result_type;
  std::string result;
  try {
    result = check_inferred_arrow_body(checked, std::move(scope), signatures, signature,
        arrow.inferred_expression_arrow, expected_result, arrow.result_type.empty());
    if (!signature.type_parameters.empty() && !supported_generic_signature_type(result))
      throw std::runtime_error("generic arrow result requires a supported type");
  } catch (...) {
    signature.inferred_arrow = declaration;
    throw;
  }
  signature.result = std::move(result);
  arrow.body = std::move(checked);
  const auto explicit_count = signature.parameters.size() - signature.captures.size();
  for (std::size_t arity = 0; arity < explicit_count; ++arity) {
    const auto adapter = signatures.find(default_adapter_name(target, arity));
    if (adapter != signatures.end()) adapter->second.result = signature.result;
  }
}
}

// @spatial
// @initcheck
