#pragma once
#include "syntax.hpp"
#include <functional>
#include <map>
#include <optional>
#include <set>

namespace source_frontend::checking {
struct Binding {
  std::string type; bool constant; std::string symbol; bool initialized;
  std::string capture_target = {};
  std::vector<Expression> capture_arguments = {};
  std::string default_target = {};
  bool direct_bound_target = false;
  bool snapshot_only = false;
  std::vector<std::string> callable_type_arguments = {};
  std::vector<Expression> callable_fallback = {};
  // A scope-local bound method owns one hidden receiver, never a copied env.
  bool owning_bound_receiver = false;
  bool cpp_pointer = false;
  bool pointee_constant = false;
  bool c_array = false;
  // Environment positions borrowed at invocation, never a callable ABI.
  std::set<std::size_t> borrowed_capture_indices = {};
};
struct Signature {
  std::vector<Parameter> parameters;
  std::string result;
  bool exported;
  std::set<std::string> captures;
  bool global_constant = false;
  Expression constant_value = {};
  bool value_method = false;
  std::string value_method_name = {};
  std::set<std::string> value_method_shadows = {};
  std::map<std::string, Binding> captured_callables = {};
  bool capture_environment_configured = false;
  std::string function_overload_name = {};
  bool class_member = false;
  bool constructor_snapshot = false;
  std::set<std::string> snapshot_only_captures = {};
  bool class_getter = false;
  bool class_setter = false;
  bool class_static_getter = false;
  std::set<std::string> class_readonly_fields = {};
  std::vector<std::string> type_parameters = {};
  std::vector<std::string> type_parameter_constraints = {};
  std::vector<std::string> type_parameter_defaults = {};
  bool rest_parameter = false;
  std::map<std::string, Expression> callable_fallbacks = {};
  // The lifted declaration stays in the function table while its lexical
  // creation site supplies the capture types needed to check its body.
  std::optional<std::reference_wrapper<Function>> inferred_arrow = {};
  std::string contextual_arrow_result = {};
  std::string contextual_flat_map_destination = {};
  bool infer_flat_map_element = false;
  bool contextual_flat_map_owning_fallback = false;
};
using Signatures = std::map<std::string, Signature>;
using Scope = std::map<std::string, Binding>;
void lower_immediate_captures(Expression& call, const Scope& scope, Signatures& signatures);
void lower_bound_capture(Statement& declaration, Scope& scope, Signatures& signatures);
void lower_array_callback_captures(Expression& expression, const Scope& scope, Signatures& signatures);
}
