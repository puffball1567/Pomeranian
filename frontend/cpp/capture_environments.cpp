// @koichiro
#include "capture_environments.hpp"
#include "callable_proofs.hpp"
#include "safe_references.hpp"
#include "native_objects.hpp"
#include "bounded_boxes.hpp"
#include "shared_boxes.hpp"
#include "tasks.hpp"
#include "channels.hpp"
#include "shared_atomics.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend::checking {
namespace {
constexpr std::size_t maximum_capture_values = 64;
using ValueKey = std::pair<std::string, std::string>;
void require_capture_binding(const std::string& name, const Binding& binding, bool constructor_snapshot) {
  if (binding.cpp_pointer) throw std::runtime_error("CppPtr cannot be captured");
  if(!channel_element(binding.type).empty()) throw std::runtime_error("Channel captures are not connected");
  if (!shared_atomic_element(binding.type).empty()) throw std::runtime_error("Atomic captures are not connected");
  if (!task_element(binding.type).empty()) throw std::runtime_error("Task captures are not connected");
  if (shared_reference_type(binding.type)) throw std::runtime_error("shared/weak captures are not connected");
  if (!bounded_box_element(binding.type).empty()) throw std::runtime_error("bounded Box captures require an ownership signature");
  if (native_object_type(binding.type)) throw std::runtime_error("native owner captures require an ownership signature");
  if (!reference_element(binding.type).empty()) throw std::runtime_error("Ref captures require a lifetime signature");
  if (!binding.initialized || ((!binding.constant || binding.snapshot_only) && !constructor_snapshot))
    throw std::runtime_error("immediate capture requires an initialized const: " + name);
}
}

CaptureEnvironment capture_environment(const Expression& reference, const Scope& scope, bool constructor_snapshot) {
  CaptureEnvironment environment;
  std::map<ValueKey, std::string> values;
  // Visible value dependencies retain their source names. A callable's
  // environment may reuse one of these slots without changing shadowing.
  for (const auto& dependency : reference.arguments) {
    const auto found = scope.find(dependency.text);
    if (found == scope.end()) continue;
    const auto& binding = found->second;
    require_capture_binding(dependency.text, binding, constructor_snapshot);
    if (!binding.capture_target.empty() || !binding.default_target.empty()) continue;
    if (environment.parameters.size() == maximum_capture_values)
      throw std::runtime_error("capture environment exceeds 64 value parameters");
    environment.parameters.push_back(Parameter{dependency.text, binding.type});
    environment.actuals.push_back(Expression{"name", dependency.text, {}});
    if (binding.callable_fallback.size() == 1)
      environment.callable_fallbacks.emplace(dependency.text, binding.callable_fallback.front());
    if (!binding.constant || binding.snapshot_only) environment.snapshot_only.insert(dependency.text);
    values.emplace(ValueKey{binding.type, binding.symbol}, dependency.text);
  }
  for (const auto& dependency : reference.arguments) {
    const auto found = scope.find(dependency.text);
    if (found == scope.end() || (found->second.capture_target.empty() && found->second.default_target.empty())) continue;
    const auto& binding = found->second;
    Binding captured{binding.type, true, "", true};
    captured.capture_target = binding.capture_target.empty() ? binding.default_target : binding.capture_target;
    captured.callable_type_arguments = binding.callable_type_arguments;
    captured.direct_bound_target = true;
    captured.owning_bound_receiver = binding.owning_bound_receiver;
    captured.borrowed_capture_indices = binding.borrowed_capture_indices;
    for (std::size_t i = 0; i < binding.capture_arguments.size(); ++i) {
      const auto& actual = binding.capture_arguments.at(i);
      if (actual.kind != "bound-capture")
        throw std::runtime_error("invalid saved callable environment");
      const ValueKey key{actual.type, actual.text};
      auto slot = values.find(key);
      if (slot == values.end()) {
        if (environment.parameters.size() == maximum_capture_values)
          throw std::runtime_error("capture environment exceeds 64 value parameters");
        const auto name = "$environment_" + dependency.text + "_" + std::to_string(i);
        environment.parameters.push_back(Parameter{name, actual.type, {},
            binding.borrowed_capture_indices.count(i) != 0});
        environment.actuals.push_back(actual);
        if (actual.callable_fallback.size() == 1)
          environment.callable_fallbacks.emplace(name, actual.callable_fallback.front());
        slot = values.emplace(key, name).first;
      } else {
        for (const auto& parameter : environment.parameters)
          if (parameter.name == slot->second && parameter.no_consume !=
              (binding.borrowed_capture_indices.count(i) != 0))
            throw std::runtime_error("inconsistent captured owner capability");
      }
      captured.capture_arguments.push_back(Expression{"name", slot->second, {}, actual.type});
    }
    environment.callables.emplace(dependency.text, std::move(captured));
  }
  return environment;
}

void check_capture_environment(const Signature& signature, const CaptureEnvironment& environment) {
  if (signature.snapshot_only_captures != environment.snapshot_only)
    throw std::runtime_error("inconsistent snapshot capture provenance");
  if (signature.captures.size() != environment.parameters.size() ||
      signature.captured_callables.size() != environment.callables.size())
    throw std::runtime_error("inconsistent immediate captures");
  if (signature.callable_fallbacks.size() != environment.callable_fallbacks.size())
    throw std::runtime_error("inconsistent captured callable proof");
  for (const auto& [name, leaf] : environment.callable_fallbacks) {
    const auto found = signature.callable_fallbacks.find(name);
    if (found == signature.callable_fallbacks.end() || !same_callable_fallback(found->second, leaf))
      throw std::runtime_error("inconsistent captured callable proof");
  }
  for (std::size_t i = 0; i < environment.parameters.size(); ++i)
    if (signature.parameters.at(i).name != environment.parameters.at(i).name ||
        signature.parameters.at(i).type != environment.parameters.at(i).type ||
        signature.parameters.at(i).no_consume != environment.parameters.at(i).no_consume)
      throw std::runtime_error("inconsistent immediate capture type");
  for (const auto& [name, binding] : environment.callables) {
    const auto found = signature.captured_callables.find(name);
    if (found == signature.captured_callables.end() || found->second.type != binding.type ||
        found->second.capture_target != binding.capture_target ||
        found->second.callable_type_arguments != binding.callable_type_arguments ||
        found->second.owning_bound_receiver != binding.owning_bound_receiver ||
        found->second.borrowed_capture_indices != binding.borrowed_capture_indices ||
        found->second.capture_arguments.size() != binding.capture_arguments.size())
      throw std::runtime_error("inconsistent captured callable target");
    for (std::size_t i = 0; i < binding.capture_arguments.size(); ++i) {
      const auto& before = found->second.capture_arguments.at(i);
      const auto& after = binding.capture_arguments.at(i);
      if (before.text != after.text || before.type != after.type)
        throw std::runtime_error("inconsistent captured callable environment");
    }
  }
}

void install_captured_callables(Scope& scope, const Signature& signature) {
  for (const auto& [name, leaf] : signature.callable_fallbacks) {
    const auto found = scope.find(name);
    if (found == scope.end() || !found->second.constant || !found->second.initialized ||
        found->second.type != leaf.type || leaf.kind != "function-ref")
      throw std::runtime_error("invalid captured callable proof");
    found->second.callable_fallback = {leaf};
  }
  for (const auto& [name, captured] : signature.captured_callables) {
    auto binding = captured;
    for (std::size_t i = 0; i < binding.capture_arguments.size(); ++i) {
      auto& argument = binding.capture_arguments.at(i);
      const auto found = scope.find(argument.text);
      bool borrowed = false;
      for (const auto& parameter : signature.parameters)
        if (parameter.name == argument.text) borrowed = parameter.no_consume;
      if (borrowed != (binding.borrowed_capture_indices.count(i) != 0) ||
          found == scope.end() || (!found->second.constant && !borrowed) || !found->second.initialized ||
          found->second.type != argument.type)
        throw std::runtime_error("invalid captured callable parameter");
      argument = Expression{"bound-capture", found->second.symbol, {}, found->second.type};
      argument.callable_fallback = found->second.callable_fallback;
    }
    if (!scope.emplace(name, std::move(binding)).second)
      throw std::runtime_error("captured callable conflicts with parameter: " + name);
  }
}
}

// @spatial
// @initcheck
