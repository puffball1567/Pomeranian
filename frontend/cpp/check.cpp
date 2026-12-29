// @koichiro
#include "integer_literals.hpp"
#include "syntax.hpp"
#include "local_aliases.hpp"
#include "native_enums.hpp"
#include "native_enum_flags.hpp"
#include "call_expressions.hpp"
#include "strings.hpp"
#include "operators.hpp"
#include "scalar_types.hpp"
#include "owned_values.hpp"
#include "owned_arrays.hpp"
#include "owned_array_comparison.hpp"
#include "owned_array_value_access.hpp"
#include "owned_array_callbacks.hpp"
#include "owned_array_algorithms.hpp"
#include "bounded_boxes.hpp"
#include "shared_boxes.hpp"
#include "tasks.hpp"
#include "channels.hpp"
#include "safe_references.hpp"
#include "floating_point.hpp"
#include "floating_classification.hpp"
#include "floating_integer.hpp"
#include "numeric_conversion.hpp"
#include "floating_math.hpp"
#include "floating_neighbors.hpp"
#include "complex_values.hpp"
#include "minmax.hpp"
#include "bit_operations.hpp"
#include "arrays.hpp"
#include "tuple_spread.hpp"
#include "tuple_types.hpp"
#include "tuple_writes.hpp"
#include "tuple_sequences.hpp"
#include "tuple_transforms.hpp"
#include "tuple_transform_bounds.hpp"
#include "dynamic_arrays.hpp"
#include "checked_array_access.hpp"
#include "collection_access.hpp"
#include "array_range_edit.hpp"
#include "map_selection.hpp"
#include "map_predicates.hpp"
#include "sequence_snapshots.hpp"
#include "dynamic_extract.hpp"
#include "dynamic_insert.hpp"
#include "dynamic_remove_range.hpp"
#include "dynamic_replace_range.hpp"
#include "array_segments.hpp"
#include "array_zip.hpp"
#include "array_set_ops.hpp"
#include "dynamic_collections.hpp"
#include "range_access.hpp"
#include "range_snapshots.hpp"
#include "maps.hpp"
#include "map_initialization.hpp"
#include "function_types.hpp"
#include "generic_types.hpp"
#include "generic_argument_context.hpp"
#include "array_callback_inference.hpp"
#include "generic_records.hpp"
#include "type_parameter_defaults.hpp"
#include "generic_function_values.hpp"
#include "function_overloads.hpp"
#include "rest_overloads.hpp"
#include "checking.hpp"
#include "callable_defaults.hpp"
#include "optional_known_calls.hpp"
#include "optional_capture_defaults.hpp"
#include "optional_generic_calls.hpp"
#include "optional_source_calls.hpp"
#include "class_generic_methods.hpp"
#include "callable_proofs.hpp"
#include "source_module_visibility.hpp"
#include "source_stdlib.hpp"
#include "module_constants.hpp"
#include "switch_promotion.hpp"
#include "integer_promotion.hpp"
#include "overload_numeric.hpp"
#include "constant_bounds.hpp"
#include "template_literals.hpp"
#include "layout_queries.hpp"
#include "byte_order.hpp"
#include "static_assertions.hpp"
#include "records.hpp"
#include "value_methods.hpp"
#include "collection_methods.hpp"
#include "class_operators.hpp"
#include "bound_methods.hpp"
#include "saved_rest_functions.hpp"
#include "capture_environments.hpp"
#include "arrow_results.hpp"
#include "arrow_arguments.hpp"
#include "call_statement_lower.hpp"
#include "borrowed_captures.hpp"
#include "class_getters.hpp"
#include "class_setters.hpp"
#include "owned_class_setters.hpp"
#include "owned_method_calls.hpp"
#include "borrowed_call_snapshots.hpp"
#include "borrowed_array_callbacks.hpp"
#include "nested_class_setters.hpp"
#include "class_field_access.hpp"
#include "class_static_getters.hpp"
#include "class_static_setters.hpp"
#include "checked_arithmetic.hpp"
#include "atomic_operations.hpp"
#include "mmio.hpp"
#include "tagged_unions.hpp"
#include "native_unions.hpp"
#include "native_structs.hpp"
#include "aggregate_bit_cast.hpp"
#include "shared_atomics.hpp"
#include "integer_safe.hpp"
#include "integer_conversion.hpp"
#include "integer_number_theory.hpp"
#include "integer_alignment.hpp"
#include "value_writes.hpp"
#include "classes.hpp"
#include "variadics.hpp"
#include "rest_inference.hpp"
#include "deferred_snapshots.hpp"
#include <algorithm>
#include <charconv>
#include <cstdint>
#include <functional>
#include <map>
#include <set>
#include <stdexcept>
#include <utility>

#include "integer_comparison.hpp"

namespace source_frontend {
namespace {
using namespace checking;
struct FlatMapExpressionContext {
  const std::string& element;
  bool owning_fallback;
  bool infer_element;
};

void check_expression(Expression& expr, const Scope& parameters,
                      Signatures& signatures, const std::string& expected = "",
                      const FlatMapExpressionContext* flat_map = nullptr) {
  if (check_pointer_read(expr, parameters)) return;
  const bool strict_equality = expr.kind == "binary" && (expr.text == "===" || expr.text == "!==");
  if (strict_equality) expr.text = expr.text == "===" ? "==" : "!=";
  const std::string no_element;
  const auto& flat_map_element = flat_map ? flat_map->element : no_element;
  const bool flat_map_owning_fallback = flat_map && flat_map->owning_fallback;
  const bool flat_map_selection = expr.kind == "select" && flat_map != nullptr;
  if (flat_map && flat_map->infer_element && expected.empty() &&
      defer_flat_map_literal(expr, [&](Expression& item, const std::string& context, bool array_operand) {
        check_expression(item, parameters, signatures, context, array_operand ? flat_map : nullptr);
        if (item.type == "void") throw std::runtime_error("void call cannot be used as an argument or operand");
      })) return;
  if (expr.kind == "range-snapshot" && expr.text == "indexed") {
    if (expr.arguments.size() != 1) throw std::runtime_error("invalid indexed range snapshot");
    auto call = std::move(expr.arguments.front());
    check_expression(call, parameters, signatures);
    if (call.kind != "sequence-entries" || call.arguments.size() != 1)
      throw std::runtime_error("indexed entries loops require the builtin array/string method; use a stored snapshot or record pattern for extensions and Maps");
    auto receiver = std::move(call.arguments.front());
    Expression checked{"checked-value", "", {}, receiver.type};
    checked.arguments.push_back(std::move(receiver));
    expr.arguments.front() = std::move(checked);
  }
  if (lower_numeric_update_unit(expr, expected)) {
    check_expression(expr, parameters, signatures, expected); return;
  }
  if (expr.kind == "type-parameter-call") {
    if (parameters.count(expr.text) || signatures.count(expr.text)) {
      expr.kind = "call";
      expr.type.clear();
    } else if (complex_type(expr.type)) {
      expr.kind = "complex-new";
      expr.text.clear();
    } else {
      expr.kind = "convert";
      expr.text = expr.type;
    }
  }
  if (expr.kind == "argument-spread")
    throw std::runtime_error("spread calls require a direct rest-parameter function");
  if (lower_class_static_access(expr, parameters, signatures)) {
    check_expression(expr, parameters, signatures, expected); return;
  }
  if ((expr.kind == "indirect-call" || expr.kind == "optional-call") && !expr.arguments.empty())
    supply_invoked_arrow_context(expr, expected, signatures, [&](Expression& argument, const std::string& context) {
      check_expression(argument, parameters, signatures, context);
    });
  const bool optional_borrow = expr.kind == "optional-call";
  if (lower_borrowed_capture_call(expr, parameters, signatures)) {
    check_expression(expr, parameters, signatures, optional_borrow ? "" : expected);
    if (optional_borrow) {
      Expression discarded{"discarded-owner-call", "", {}, "void"};
      discarded.resolved_target = true;
      discarded.arguments.push_back(std::exchange(expr, Expression{}));
      expr = std::move(discarded);
    }
    return;
  }
  if (lower_optional_source_call(expr, parameters, signatures,
      [&](Expression& value, const std::string& context) {
        check_expression(value, parameters, signatures, context);
      })) {
    check_expression(expr, parameters, signatures, expected); return;
  }
  if (lower_optional_generic_call(expr, parameters, signatures,
      [&](Expression& value, const std::string& context) {
        check_expression(value, parameters, signatures, context);
      })) {
    check_expression(expr, parameters, signatures, expected); return;
  }
  if (lower_optional_capture_defaults(expr, parameters, signatures)) {
    check_expression(expr, parameters, signatures, expected); return;
  }
  if (lower_optional_known_call(expr, parameters, signatures,
      [&](Expression& argument, const std::string& context) {
        check_expression(argument, parameters, signatures, context);
      })) {
    check_expression(expr, parameters, signatures, expected); return;
  }
  if (expr.kind == "class-new" && expected.empty() && class_type_name(expr.type)) {
    const auto type = expr.type;
    check_expression(expr, parameters, signatures, type); return;
  }
  // Method receivers and overload arguments can be checked before selecting
  // a target. Consume the private wrapper without revisiting lowered names.
  if (expr.kind == "checked-value") {
    if (expr.arguments.size() != 1) throw std::runtime_error("invalid checked value");
    auto value = std::move(expr.arguments.front());
    expr = std::move(value);
    return;
  }
  if (expr.kind == "logical-assignment-value") {
    auto value = std::move(expr.arguments.at(0));
    check_expression(value, parameters, signatures, "bool");
    if (value.type != "bool") throw std::runtime_error("logical assignment requires a boolean value");
    expr = std::move(value);
    return;
  }
  if (expr.kind == "bound-capture") { expr.kind = "name"; return; }
  if (expr.kind == "discarded-owner-call") {
    if (expr.arguments.size() != 1 || expr.arguments.front().kind != "call")
      throw std::runtime_error("invalid discarded owning call");
    // Its child already passed ordinary call checking. Rechecking would
    // resolve generated receiver names a second time.
    expr.type = "void";
    return;
  }
  if (expr.kind == "string-literal") { expr.type = "string"; return; }
  if (expr.kind == "rest-array") {
    const auto type = expected.empty() ? infer_rest_array_type(expr, [&](Expression& value) {
      check_expression(value, parameters, signatures);
    }) : expected;
    const auto element = dynamic_array_element(type);
    for (auto& item : expr.arguments) {
      if (item.kind == "array-spread") continue;
      // A rest parameter requires its selected element type. The lowered
      // array literal would otherwise apply aggregate list conversions.
      check_expression(item, parameters, signatures, element);
      if (item.type != element) throw std::runtime_error("rest argument type mismatch");
      Expression checked{"checked-value", "", {}, element};
      checked.arguments.push_back(std::move(item));
      item = std::move(checked);
    }
    expr.kind = "array-new";
    check_expression(expr, parameters, signatures, type);
    return;
  }
  if (lower_tuple_spreads(expr, expected, [&](Expression& value, const std::string& context) {
    check_expression(value, parameters, signatures, context);
  })) return;
  if (expr.kind == "array-new" && positional_tuple_type(expected)) {
    const auto fields = record_fields(expected);
    if (expr.arguments.size() != fields.size()) throw std::runtime_error("tuple literal length does not match its result type");
    for (const auto& argument : expr.arguments)
      if (argument.kind == "array-spread") throw std::runtime_error("tuple spread is not supported");
    expr.kind = "record-new";
    for (const auto& field : fields) expr.fields.push_back(field.first);
  }
  if (expr.kind == "array-new" && !dynamic_array_element(expected).empty()) {
    if (!lower_dynamic_array_spreads(expr, expected)) expr.kind = "dynamic-new";
  }
  if (expr.kind == "array-new") lower_array_spreads(expr);
  if (expr.kind == "record-new" && native_struct_type(expected)) {
    check_native_struct_initializer(expr, expected, [&](Expression& value, const std::string& member) {
      check_expression(value, parameters, signatures, member);
    });
    return;
  }
  if (expr.kind == "record-new") lower_record_spreads(expr);
  if (expr.kind == "record-new" && native_union_type(expected)) {
    if (expr.fields.empty() && expr.arguments.empty()) {
      expr.kind = "native-union-value-init";
      expr.type = expected;
      return;
    }
    if (expr.fields.size() != 1 || expr.arguments.size() != 1)
      throw std::runtime_error("native union initializer requires exactly one named member");
    const auto& field = expr.fields.front();
    const auto type = native_union_field(expected, field);
    auto& value = expr.arguments.front();
    check_expression(value, parameters, signatures, type);
    if (value.type != type) throw std::runtime_error("native union initializer type mismatch");
    expr.kind = "native-union-new";
    expr.type = expected;
    expr.text = field;
    expr.fields.clear();
    return;
  }
  if (expr.kind == "layout-size" || expr.kind == "layout-align" || expr.kind == "layout-offset") {
    if (!layout_value_type(expr.text)) throw std::runtime_error("layout query requires a value type with a proven numeric or boolean layout");
    value_storage_units(expr.text);
    if (expr.kind == "layout-offset") check_layout_path(expr.text, expr.fields);
    expr.type = "i64"; return;
  }
  if (expr.kind == "local-function-ref") {
    bind_value_method_shadows(expr, parameters, signatures);
    for (const auto& dependency : expr.arguments)
      if (parameters.count(dependency.text)) throw std::runtime_error("local arrow capture is not supported: " + dependency.text);
    supply_arrow_context(expr, expected, signatures);
    infer_local_arrow_result(expr.text, signatures);
    expr.kind = "name"; expr.arguments.clear();
  }
  if (expr.kind == "function-nil") {
    if (!shared_atomic_element(expected).empty()) { expr.kind = "atomic-nil"; expr.type = expected; return; }
    if (!channel_element(expected).empty()) { expr.kind = "channel-nil"; expr.type = expected; return; }
    if (!task_element(expected).empty()) { expr.kind = "task-nil"; expr.type = expected; return; }
    if (shared_reference_type(expected)) { expr.kind = shared_box_element(expected).empty() ? "weak-nil" : "shared-nil"; expr.type = expected; return; }
    if (!reference_element(expected).empty()) { expr.kind = "ref-nil"; expr.type = expected; return; }
    if (!is_function_type(expected)) throw std::runtime_error("null requires a contextual function signature");
    expr.type = expected; return;
  }
  if (expr.kind == "binary" && expr.text == "??") {
    auto& left = expr.arguments.at(0);
    auto& right = expr.arguments.at(1);
    if (left.kind == "function-nil" && expected.empty()) {
      check_expression(right, parameters, signatures);
      check_expression(left, parameters, signatures, right.type);
    } else {
      check_expression(left, parameters, signatures, expected);
      check_expression(right, parameters, signatures, left.type);
    }
    if (!is_function_type(left.type) || left.type != right.type) throw std::runtime_error("null coalescing requires matching function signatures");
    expr.kind = "function-coalesce"; expr.text.clear(); expr.type = left.type; return;
  }
  if (expr.kind == "binary" && (expr.arguments.at(0).kind == "function-nil" || expr.arguments.at(1).kind == "function-nil")) {
    if (expr.text != "==" && expr.text != "!=") throw std::runtime_error("null only supports equality comparisons");
    const auto index = expr.arguments.at(0).kind == "function-nil" ? 1 : 0;
    auto value = expr.arguments.at(index);
    check_expression(value, parameters, signatures);
    if (!shared_box_element(value.type).empty()) {
      const bool negate = expr.text == "==";
      expr = Expression{"shared-has", "", {value}, "bool"};
      if (negate) expr = Expression{"unary", "!", {expr}, "bool"};
      return;
    }
    if (!reference_element(value.type).empty()) {
      const bool negate = expr.text == "==";
      expr = Expression{"ref-has", "", {value}, "bool"};
      if (negate) expr = Expression{"unary", "!", {expr}, "bool"};
      return;
    }
    if (!is_function_type(value.type)) throw std::runtime_error("null comparison requires a function value");
    const bool negate = expr.text == "!=";
    expr = Expression{"function-isnil", "", {value}, "bool"};
    if (negate) expr = Expression{"unary", "!", {expr}, "bool"};
    return;
  }
  if (expr.kind == "floating-literal" || (expr.kind == "literal" && floating_type(expected))) {
    expr.kind = "floating-literal";
    expr.type = floating_type(expected) ? expected : floating_type(expr.type) ? expr.type : "f64";
    check_floating_literal(expr.text, expr.type);
  } else if (expr.kind == "literal") {
    if (integer_parameter_type(expected))
      throw std::runtime_error("generic integer literal requires an explicit concrete type");
    // Without an integer context the literal has its C++ [lex.icon] type.
    expr.type = integer_type(expected) ? expected : integer_literal_type(expr.text, expr.literal_category);
    // A negated decimal literal that only uint64 can hold (for example
    // -9223372036854775808) is negated modulo 2^64, as Clang and GCC do.
    if (!integer_type(expected) && expr.type == "u64" && expr.text.starts_with("-"))
      expr.text = std::to_string(0ULL - std::stoull(expr.text.substr(1)));
    check_integer_literal(expr.text, expr.type);
  } else if (expr.kind == "boolean") { expr.type = "bool";
  } else if (expr.kind == "enum-member") {
    return;
  } else if (expr.kind == "name") {
    if (!parameters.count(expr.text)) {
      const auto selected = select_overloaded_function_reference(expr.text, expected, signatures);
      if (!selected.empty()) expr.text = selected;
      if (!signatures.count(expr.text)) {
        reject_overloaded_value_method_use(expr.text, signatures);
        throw std::runtime_error("unknown value: " + expr.text);
      }
      const auto& signature = signatures.at(expr.text);
      if (has_alias_parameters(signature.parameters))
        throw std::runtime_error("native alias parameters require direct calls");
      if (signature.rest_parameter) throw std::runtime_error("rest function values are not supported: " + expr.text);
      if (signature.global_constant) {
        if (!expr.type_arguments.empty()) throw std::runtime_error("module constants do not accept type arguments");
        expr = signature.constant_value;
        if (expr.kind == "literal") expr.kind = "typed-constant";
        return;
      }
      if (signature.exported) throw std::runtime_error("exported entry cannot be used as a function value");
      specialize_function_reference(expr, signature, expected); return;
    }
    const auto binding = parameters.at(expr.text);
    if (!expr.type_arguments.empty()) throw std::runtime_error("local values do not accept type arguments");
    if (!binding.initialized) throw std::runtime_error("value used before initialization: " + expr.text);
    if (binding.cpp_pointer) throw std::runtime_error("CppPtr requires an explicit [0] access");
    if (!binding.capture_target.empty()) throw std::runtime_error("bound captured callable may only be directly invoked");
    expr.type = binding.type;
    expr.text = binding.symbol;
    expr.callable_fallback = binding.callable_fallback;
  } else if (expr.kind == "member-call") {
    if (expr.arguments.empty()) throw std::runtime_error("missing value method receiver");
    auto& receiver = expr.arguments.front();
    const bool infer_concat_receiver = flat_map && flat_map->infer_element && expected.empty() &&
        (receiver.kind == "array-new" || receiver.kind == "select" ||
            (receiver.text == "concat" && (receiver.kind == "call" || receiver.kind == "member-call")));
    if (expr.text == "concat" && (infer_concat_receiver || !flat_map_element.empty()) &&
        !has_declared_collection_method(expr, signatures)) {
      const auto context = receiver.kind == "array-new" && !flat_map_element.empty() ?
          flat_map_owning_literal_context(receiver, flat_map_element) : std::string{};
      check_expression(receiver, parameters, signatures, context, flat_map);
    } else check_expression(receiver, parameters, signatures);
    lower_value_method_call(expr, parameters, signatures,
        [&](Expression& argument, const std::string& context) {
          check_expression(argument, parameters, signatures, context);
        });
    if (expr.kind == "array-concat")
      check_expression(expr, parameters, signatures, expected, flat_map);
    else check_expression(expr, parameters, signatures, expected);
    return;
  } else if (expr.kind == "indirect-call" || expr.kind == "optional-call") {
    if (lower_default_indirect_call(expr, parameters, signatures)) {
      check_expression(expr, parameters, signatures, expected); return;
    }
    lower_immediate_captures(expr, parameters, signatures);
    check_expression(expr.arguments.at(0), parameters, signatures);
    if (!is_function_type(expr.arguments.at(0).type)) throw std::runtime_error("callee expression is not a function");
    const auto shape = function_shape(expr.arguments.at(0).type);
    if (expr.arguments.size() != shape.parameters.size() + 1) throw std::runtime_error("indirect call argument count mismatch");
    for (std::size_t i = 0; i < shape.parameters.size(); ++i) {
      auto& argument = expr.arguments.at(i + 1);
      const auto& target = shape.parameters.at(i);
      check_expression(argument, parameters, signatures, copy_argument_context(argument, target));
      if (!convert_implicitly(argument, target)) throw std::runtime_error("indirect call argument type mismatch");
    }
    expr.type = expr.kind == "optional-call" ? "void" : shape.result; return;
  } else if (expr.kind == "call") {
    if (!expr.resolved_target && parameters.count(expr.text)) {
      if (!expr.type_arguments.empty()) throw std::runtime_error("local function values do not accept type arguments");
      const auto& binding = parameters.at(expr.text);
      if (!binding.capture_target.empty() && (binding.direct_bound_target ||
          has_default_parameters(signatures.at(binding.capture_target).parameters))) {
        if (!binding.initialized) throw std::runtime_error("captured callable used before initialization");
        expr.text = binding.capture_target;
        expr.resolved_target = true;
        expr.type_arguments = binding.callable_type_arguments;
        expr.arguments.insert(expr.arguments.begin(), binding.capture_arguments.begin(), binding.capture_arguments.end());
        check_expression(expr, parameters, signatures, expected); return;
      }
      if (!binding.default_target.empty()) {
        if (!binding.initialized) throw std::runtime_error("local default callable used before initialization");
        expr.text = binding.default_target;
        expr.resolved_target = true;
        expr.type_arguments = binding.callable_type_arguments;
        check_expression(expr, parameters, signatures, expected); return;
      }
      expr.arguments.insert(expr.arguments.begin(), Expression{"name", expr.text, {}});
      expr.kind = "indirect-call"; expr.text.clear();
      check_expression(expr, parameters, signatures, expected); return;
    }
    const auto found = signatures.find(expr.text);
    if (found == signatures.end()) {
      const auto candidates = function_overload_candidates(expr.text, signatures);
      if (!candidates.empty()) {
        const auto check_argument = [&](Expression& argument, const std::string& context) {
          check_expression(argument, parameters, signatures, context);
        };
        bool rest = false;
        for (const auto& target : candidates) rest = rest || signatures.at(target).rest_parameter;
        expr.text = rest ? select_rest_overload(expr, candidates, signatures, check_argument) :
            select_fixed_overload(expr, candidates, 0, signatures, check_argument, "function overload");
        check_expression(expr, parameters, signatures, expected); return;
      }
      reject_overloaded_value_method_use(expr.text, signatures);
      if (const auto enum_flag=native_enum_flag_builtin(expr.text); !enum_flag.empty()) {expr.kind=enum_flag;
      } else if (expr.text=="enumValue") { expr.kind="enum-value";
      } else if(expr.text=="channelSend" || expr.text=="channelReceive" || expr.text=="channelClose" || expr.text=="channelHas") {
        expr.kind=expr.text=="channelSend" ? "channel-send" : expr.text=="channelReceive" ? "channel-receive" : expr.text=="channelClose" ? "channel-close" : "channel-has";
      } else if (expr.text == "startTask" || expr.text == "taskHas" || expr.text == "taskJoin") {
        expr.kind = expr.text == "startTask" ? "task-start" : expr.text == "taskHas" ? "task-has" : "task-join";
      } else if (expr.text == "sharedBox" || expr.text == "sharedHas" || expr.text == "sharedRead" || expr.text == "sharedEqual" || expr.text == "weakBox" || expr.text == "weakRead" || expr.text == "weakEqual") {
        expr.kind = expr.text == "sharedBox" ? "shared-new" : expr.text == "sharedHas" ? "shared-has" : expr.text == "sharedRead" ? "shared-read" : expr.text == "sharedEqual" ? "shared-equal" : expr.text == "weakBox" ? "weak-new" : expr.text == "weakRead" ? "weak-read" : "weak-equal";
      } else if (expr.text == "real" || expr.text == "imag") {
        expr.kind = expr.text == "real" ? "complex-real" : "complex-imag";
      } else if (expr.text == "boxRef" || expr.text == "refHas" || expr.text == "refRead" || expr.text == "refEqual") {
        expr.kind = expr.text == "boxRef" ? "ref-new" : expr.text == "refHas" ? "ref-has" : expr.text == "refRead" ? "ref-read" : "ref-equal";
      } else if (expr.text == "tryBox" || expr.text == "boxHas" || expr.text == "boxReadChecked" || expr.text == "boxWriteChecked") {
        expr.kind = expr.text == "tryBox" ? "bounded-new" : expr.text == "boxHas" ? "bounded-has" : expr.text == "boxReadChecked" ? "bounded-read" : "bounded-write";
      } else if (const auto owned_operation = owned_array_builtin(expr.text); !owned_operation.empty()) {
        expr.kind = owned_operation;
      } else if (expr.text == "box" || expr.text == "boxRead" || expr.text == "boxWrite") {
        expr.kind = expr.text == "box" ? "owned-new" : expr.text == "boxRead" ? "owned-read" : "owned-write";
      } else if (expr.text == "len") {
        if (expr.arguments.size() != 1) throw std::runtime_error("len requires one argument");
        expr.kind = "array-len";
      } else if (expr.text == "mapKeys" || expr.text == "mapValues") {
        expr.kind = expr.text == "mapKeys" ? "map-keys" : "map-values";
      } else if (expr.text == "mapFromArrays" || expr.text == "mapMerge") {
        expr.kind = expr.text == "mapFromArrays" ? "map-from-arrays" : "map-merge";
      } else if (expr.text == "mapEntries" || expr.text == "mapPairs" || expr.text == "mapFromEntries" || expr.text == "mapFromPairs") {
        expr.kind = expr.text == "mapEntries" ? "map-entries" :
            expr.text == "mapPairs" ? "map-pairs" :
            expr.text == "mapFromPairs" ? "map-from-pairs" : "map-from-entries";
      } else if (expr.text == "mapGetOr") {
        expr.kind = "map-get-or";
      } else if (expr.text == "mapPick" || expr.text == "mapOmit") {
        expr.kind = expr.text == "mapPick" ? "map-pick" : "map-omit";
      } else if (expr.text == "mapFilter" || expr.text == "mapPartition") {
        expr.kind = expr.text == "mapFilter" ? "map-filter" : "map-partition";
      } else if (expr.text == "mapTake" || expr.text == "mapClear") {
        expr.kind = expr.text == "mapTake" ? "map-take" : "map-clear";
      } else if (expr.text == "mapInsertIfAbsent" || expr.text == "mapReplace" || expr.text == "mapExchange") {
        expr.kind = expr.text == "mapInsertIfAbsent" ? "map-insert-if-absent" :
            expr.text == "mapReplace" ? "map-replace" : "map-exchange";
      } else if (expr.text == "mapGet" || expr.text == "mapSet" || expr.text == "mapHas" || expr.text == "mapDelete") {
        expr.kind = expr.text == "mapGet" ? "map-get" : expr.text == "mapSet" ? "map-set" : expr.text == "mapHas" ? "map-has" : "map-delete";
      } else if (expr.text == "arrayPop" || expr.text == "arrayShift" || expr.text == "arrayRemoveAt") {
        expr.kind = expr.text == "arrayPop" ? "dynamic-pop" : expr.text == "arrayShift" ? "dynamic-shift" : "dynamic-remove";
      } else if (expr.text == "arrayInsertAt") {
        expr.kind = "dynamic-insert";
      } else if (expr.text == "arrayInsertAllAt") {
        expr.kind = "dynamic-insert-all";
      } else if (expr.text == "arrayExtractRange" || expr.text == "arrayEraseRange") {
        expr.kind = expr.text == "arrayExtractRange" ? "dynamic-extract-range" : "dynamic-erase-range";
      } else if (expr.text == "arrayReplaceRange" || expr.text == "arrayExchangeRange") {
        expr.kind = expr.text == "arrayReplaceRange" ? "dynamic-replace-range" : "dynamic-exchange-range";
      } else if (expr.text == "arrayChunks" || expr.text == "arrayWindows") {
        expr.kind = expr.text == "arrayChunks" ? "array-chunks" : "array-windows";
      } else if (expr.text == "arrayZip" || expr.text == "arrayZipExact" || expr.text == "arrayUnzip") {
        expr.kind = expr.text == "arrayZip" ? "array-zip" : expr.text == "arrayZipExact" ? "array-zip-exact" : "array-unzip";
      } else if (expr.text == "arrayDistinct" || expr.text == "arrayUnion" || expr.text == "arrayIntersection" || expr.text == "arrayDifference") {
        expr.kind = expr.text == "arrayDistinct" ? "array-distinct" : expr.text == "arrayUnion" ? "array-union" :
            expr.text == "arrayIntersection" ? "array-intersection" : "array-difference";
      } else if (expr.text == "append" || expr.text == "arrayRead" || expr.text == "arrayWrite") {
        expr.kind = expr.text == "append" ? "dynamic-append" : expr.text == "arrayRead" ? "dynamic-read" : "dynamic-write";
      } else if (!floating_classification_operation(expr.text).empty()) {
        expr.kind = "float-classify";
        expr.text = floating_classification_operation(expr.text);
      } else if (!floating_neighbor_operation(expr.text).empty()) {
        expr.kind = "float-neighbor";
        expr.text = floating_neighbor_operation(expr.text);
      } else if (floating_math_name(expr.text)) {
        expr.kind = "float-math";
      } else if (!integer_alignment_operation(expr.text).empty()) {
        expr.kind = integer_alignment_operation(expr.text);
      } else if (!integer_number_theory_operation(expr.text).empty()) {
        expr.kind = integer_number_theory_operation(expr.text);
      } else if (!integer_safe_operation(expr.text).empty()) {
        expr.kind = integer_safe_operation(expr.text);
      } else if (expr.text == "mmioRead" || expr.text == "mmioWrite") {
        check_mmio(expr, [&](Expression& argument, const std::string& context) {
          check_expression(argument, parameters, signatures, context);
        });
        return;
      } else if (tagged_union_builtin(expr.text)) {
        check_tagged_union(expr, [&](Expression& argument, const std::string& context) {
          check_expression(argument, parameters, signatures, context);
        });
        return;
      } else if (const auto operation = atomic_operation(expr.text); !operation.empty()) {
        check_atomic_operation(expr, operation, parameters, [&](Expression& argument, const std::string& context) {
          check_expression(argument, parameters, signatures, context);
        });
        return;
      } else if (checked_arithmetic_name(expr.text)) {
        expr.kind = expr.text == "checkedAdd" ? "checked-add" : expr.text == "checkedSub" ? "checked-sub" : "checked-mul";
      } else if (saturating_arithmetic_name(expr.text)) {
        expr.kind = expr.text == "saturatingAdd" ? "saturating-add" : expr.text == "saturatingSub" ? "saturating-sub" : "saturating-mul";
      } else if (expr.text == "assert") {
        expr.kind = "runtime-assert";
      } else if (expr.text == "stringFromBytes") {
        expr.kind = "string-from-bytes";
      } else if (expr.text == "stringToBytes") {
        expr.kind = "string-to-bytes";
        expr.type = dynamic_array_type("u8");
      } else if (expr.text == "__pomecConsoleWrite" || expr.text == "__pomecConsoleFlush") {
        expr.kind = expr.text == "__pomecConsoleWrite" ? "console-write" : "console-flush";
      } else if (expr.text == "__pomecConsoleReadByte" || expr.text == "__pomecConsoleReadLine") {
        expr.kind = expr.text == "__pomecConsoleReadByte" ? "console-read-byte" : "console-read-line";
      } else if (expr.text == "__pomecConsoleReadBytes" || expr.text == "__pomecConsoleWriteBytes") {
        expr.kind = expr.text == "__pomecConsoleReadBytes" ? "console-read-bytes" : "console-write-bytes";
      } else if (expr.text == "__pomecConsoleReadAllBytes" || expr.text == "__pomecConsoleReadAllText") {
        expr.kind = expr.text == "__pomecConsoleReadAllBytes" ? "console-read-all-bytes" : "console-read-all-text";
      } else if (expr.text == "formatInteger") {
        expr.kind = "string-from-integer";
      } else if (expr.text == "includes" || expr.text == "replace" || expr.text == "replaceAll") {
        expr.kind = expr.text == "includes" ? "string-includes" : expr.text == "replace" ? "string-replace" : "string-replace-all";
      } else if (expr.text == "indexOf" || expr.text == "lastIndexOf" || expr.text == "startsWith" || expr.text == "endsWith") {
        expr.kind = expr.text == "indexOf" ? "string-find" : expr.text == "lastIndexOf" ? "string-find-last" : expr.text == "startsWith" ? "string-prefix" : "string-suffix";
      } else if (expr.text == "staticAssert") {
        expr.kind = "static-assert";
      } else if (expr.text == "toBytesLE" || expr.text == "toBytesBE") {
        expr.kind = expr.text == "toBytesLE" ? "bytes-encode-le" : "bytes-encode-be";
      } else if (expr.text == "concat") {
        expr.kind = "array-concat";
      } else if (expr.text == "flat") {
        expr.kind = "array-flat";
      } else if (expr.text == "toReversed" || expr.text == "withElement" || expr.text == "toSorted") {
        expr.kind = expr.text == "toSorted" ? "array-sorted" : expr.text == "toReversed" ? "array-reversed" : "array-with";
        if (expr.text == "toSorted" && expr.arguments.size() != 1) expr.kind = "array-toSorted";
      } else if (expr.text == "repeat") {
        expr.kind = "array-repeat";
      } else if (expr.text == "slice") {
        expr.kind = "array-slice";
      } else if (expr.text == "toSpliced") {
        expr.kind = "array-splice";
      } else if (expr.text == "toFilled" || expr.text == "toCopiedWithin") {
        expr.kind = expr.text == "toFilled" ? "array-fill-range" : "array-copy-within";
      } else if (array_algorithm_name(expr.text)) {
        expr.kind = "array-" + expr.text;
      } else if (integer_comparison_name(expr.text) || expr.text == "fitsInteger") {
        expr.kind = expr.text == "fitsInteger" ? "integer-in-range" : "integer-compare";
      } else if (bit_count_name(expr.text)) {
        expr.kind = "bit-count";
      } else if (bit_transform_name(expr.text)) {
        expr.kind = "bit-transform";
      } else if (bit_shape_name(expr.text)) {
        expr.kind = "bit-shape";
      } else {
        if (expr.text != "min" && expr.text != "max") throw std::runtime_error("unknown function: " + expr.text);
        expr.kind = "minmax";
      }
    } else if (!lower_console_value_call(expr)) {
      if (found->second.global_constant) throw std::runtime_error("module constant cannot be called: " + expr.text);
      const auto& formal = found->second.parameters;
      if (found->second.rest_parameter) {
        const auto target = expr.text;
        pack_rest_arguments(expr, formal, found->second.captures.size());
        if (expr.text != target) {
          check_expression(expr, parameters, signatures, expected);
          return;
        }
      }
      const auto type_count = found->second.type_parameters.size();
      expr.type_arguments = resolve_generic_prefix(found->second, expr.type_arguments);
      const bool infer_type_arguments = expr.type_arguments.size() < type_count;
      if (!infer_type_arguments) {
        expr.type_arguments = resolve_generic_arguments(found->second, expr.type_arguments);
      }
      std::size_t required = formal.size();
      while (required > 0 && !formal.at(required - 1).default_value.kind.empty()) --required;
      if (expr.arguments.size() < required || expr.arguments.size() > formal.size()) throw std::runtime_error("argument count mismatch: " + expr.text);
      if (!infer_type_arguments) expr.type = specialize_type(found->second.result, found->second, expr.type_arguments);
    }
  }
  lower_owned_array_algorithm(expr, [&](Expression& value, const std::string& context) {
    check_expression(value, parameters, signatures, context);
  });
  const bool array_callback = owned_array_callback_operation(expr.kind) ||
      (expr.kind.rfind("array-", 0) == 0 && array_algorithm_name(expr.kind.substr(6)));
  const bool contextual_callback = array_callback && expr.arguments.size() > 1 &&
      has_inferred_arrow(expr.arguments.at(1), signatures);
  if (array_callback && !contextual_callback)
    lower_array_callback_captures(expr, parameters, signatures);
  const bool map_predicate = map_predicate_operation(expr.kind);
  if (map_predicate) require_map_predicate_operands(expr);
  const bool inferred_flat_map_concat = flat_map && flat_map->infer_element && expected.empty() &&
      expr.kind == "array-concat";
  const bool flat_map_concat = inferred_flat_map_concat || (!flat_map_element.empty() &&
      (expr.kind == "array-concat" || expr.kind == "dynamic-concat"));
  for (std::size_t i = 0; i < expr.arguments.size(); ++i) {
    if (i == 1 && map_predicate) prepare_map_predicate_callback(expr, parameters, signatures);
    if (i == 1 && contextual_callback) {
      supply_array_arrow_context(expr, expected, signatures, [&](Expression& value, const std::string& context) {
        check_expression(value, parameters, signatures, context);
      });
      lower_array_callback_captures(expr, parameters, signatures);
    }
    if (i == 1) infer_array_callback_arguments(expr, parameters, signatures,
        [&](Expression& value, const std::string& context) {
          check_expression(value, parameters, signatures, context);
        });
    auto& argument = expr.arguments.at(i);
    const bool flat_map_arm = flat_map_selection && i != 0;
    // Literal range checking waits until all typed operands establish the width.
    if (expr.kind == "minmax" && (argument.kind == "literal" || argument.kind == "floating-literal")) continue;
    std::string context;
    if (expr.kind == "call") {
      const auto& signature = signatures.at(expr.text);
      if (!signature.parameters.at(i).cpp_alias.empty()) {
        const auto& parameter = signature.parameters.at(i);
        if (alias_temporary_candidate(argument, parameter)) {
          check_expression(argument, parameters, signatures, parameter.type);
          check_alias_temporary(argument, parameter.type, parameter.cpp_alias);
        } else {
          check_alias_argument(argument, parameter, parameters, [&](Expression& index) {
            check_expression(index, parameters, signatures);
          });
        }
        continue;
      }
      if (expr.type_arguments.size() == signature.type_parameters.size())
        context = copy_argument_context(argument, specialize_type(signature.parameters.at(i).type, signature, expr.type_arguments));
      else context = generic_argument_context(signature, expr.arguments, i, expr.type_arguments);
    }
    else if (expr.kind == "map-entry-constructor" && i == 0) context = map_constructor_context(expr);
    else if (builtin_int64_argument(expr, i)) context = "i64";
    else if (expr.kind == "map-merge" && i == 1) context = expr.arguments.at(0).type;
    else if (i == 1 && map_selection_operation(expr.kind)) context = map_selection_key_context(expr);
    else if (expr.kind.rfind("map-", 0) == 0 && expr.kind != "map-from-arrays" && !map_predicate_operation(expr.kind) && i > 0) {
      const auto shape = map_shape(expr.arguments.at(0).type);
      context = i == 1 ? shape.first : shape.second;
    }
    else if (expr.kind == "task-start" && i >= 1 && is_function_type(expr.arguments.at(0).type)) {
      const auto shape = function_shape(expr.arguments.at(0).type);
      if (shape.parameters.size() == expr.arguments.size() - 1) context = shape.parameters.at(i - 1);
    }
    else if(expr.kind=="channel-new") context="i64";
    else if (expr.kind == "atomic-new") context = shared_atomic_element(expr.text);
    else if(expr.kind=="channel-send" && i==1) context=channel_element(expr.arguments.at(0).type);
    else if (expr.kind == "shared-new") context = shared_box_element(expected);
    else if ((expr.kind == "shared-equal" || expr.kind == "weak-equal") && i == 1) context = expr.arguments.at(0).type;
    else if (expr.kind == "complex-new") context = complex_component(expr.type);
    else if (expr.kind == "owned-new") context = owned_value_element(expected);
    else if (expr.kind == "bounded-new") context = bounded_box_element(expected);
    else if (expr.kind == "bounded-write" && i == 1) context = bounded_box_element(expr.arguments.at(0).type);
    else if (expr.kind == "owned-write" && i == 1) context = owned_value_element(expr.arguments.at(0).type);
    else if (expr.kind == "ref-equal" && i == 1) context = expr.arguments.at(0).type;
    else if ((owned_array_comparison_operation(expr.kind) || expr.kind == "string-prefix" || expr.kind == "string-suffix") && i == 1 && !owned_array_payload(expr.arguments.at(0).type).empty())
      context = expr.arguments.at(0).type;
    else if ((expr.kind == "dynamic-box-find-or" || expr.kind == "dynamic-box-find-last-or") && i == 2) context = owned_array_payload(expr.arguments.at(0).type);
    else if (expr.kind == "dynamic-box-splice" && i >= 3) context = owned_value_type(owned_array_payload(expr.arguments.at(0).type));
    else if (expr.kind == "dynamic-box-fill" && i == 1) context = owned_array_payload(expr.arguments.at(0).type);
    else if (expr.kind == "dynamic-box-write" && i == 2) context = owned_array_payload(expr.arguments.at(0).type);
    else if (expr.kind == "dynamic-box-replace" && i == 2) context = owned_value_type(owned_array_payload(expr.arguments.at(0).type));
    else if ((expr.kind == "dynamic-box-push" && i == 1) || (expr.kind == "dynamic-box-insert" && i == 2))
      context = owned_value_type(owned_array_payload(expr.arguments.at(0).type));
    else if (expr.kind == "dynamic-new") context = dynamic_array_element(expected);
    else if (dynamic_extract_operation(expr.kind) && i == 0) context = dynamic_extract_context(expected);
    else if (dynamic_remove_range_operation(expr.kind) && i == 0) context = dynamic_remove_range_context(expr, expected);
    else if (dynamic_replace_range_operation(expr.kind)) context = dynamic_replace_range_context(expr, i, expected);
    else if (array_segment_operation(expr.kind) && i == 0) context = array_segment_context(expr, expected);
    else if (array_zip_operation(expr.kind)) context = array_zip_context(expr, i, expected);
    else if (array_set_operation(expr.kind)) context = array_set_context(expr, i, expected);
    else if (dynamic_insert_operation(expr.kind)) context = dynamic_insert_context(expr, i, expected);
    else if (expr.kind == "dynamic-concat") context = expected;
    else if (expr.kind == "dynamic-append" && i == 0) context = expected;
    else if (expr.kind == "dynamic-append" && i > 0) context = dynamic_array_element(expr.arguments.at(0).type);
    else if (i == 2 && sequence_fallback_access(expr.kind) && !owned_array_payload(expr.arguments.front().type).empty())
      context = owned_array_payload(expr.arguments.front().type);
    else if (i == 2 && (sequence_fallback_access(expr.kind) || sequence_write_operation(expr.kind)))
      context = sequence_access_element(expr.arguments.front().type);
    else if (array_range_edit_operation(expr.kind)) context = array_range_edit_context(expr, i, expected);
    else if ((expr.kind == "dynamic-read" || expr.kind == "dynamic-write") && i == 0 && argument.kind == "array-new")
      context = checked_array_access_context(expr, expected);
    else if (expr.kind == "dynamic-write" && i == 2) {
      context = dynamic_array_element(expr.arguments.at(0).type);
      if (context.empty()) context = array_element(expr.arguments.at(0).type);
    }
    else if ((expr.kind == "array-slice" || expr.kind == "array-reversed" || expr.kind == "array-splice") && i == 0 && argument.kind == "array-new" && !dynamic_array_element(expected).empty())
      context = expected;
    else if ((expr.kind == "dynamic-box-index-of" || expr.kind == "dynamic-box-last-index-of" || expr.kind == "dynamic-box-includes" || expr.kind == "string-find" || expr.kind == "string-find-last" || expr.kind == "string-includes") && i == 1 && !owned_array_payload(expr.arguments.at(0).type).empty())
      context = owned_array_payload(expr.arguments.at(0).type);
    else if ((expr.kind == "string-find" || expr.kind == "string-find-last" || expr.kind == "string-includes") && i == 1 && !dynamic_array_element(expr.arguments.at(0).type).empty())
      context = dynamic_array_element(expr.arguments.at(0).type);
    else if (expr.kind == "tuple-with" && i == 2) {
      const auto fields = record_fields(expr.arguments.front().type);
      context = fields.at(tuple_bound(expr.arguments.at(1), fields.size(), true)).second;
    }
    else if (expr.kind == "array-new") context = array_element(expected);
    else if (expr.kind == "array-repeat" && i == 0) context = array_element(expected);
    else if ((expr.kind == "string-find" || expr.kind == "string-find-last" || expr.kind == "string-includes") && i == 1 && !array_element(expr.arguments.at(0).type).empty()) context = array_element(expr.arguments.at(0).type);
    else if ((expr.kind == "array-reversed" || expr.kind == "array-with" || expr.kind == "array-sorted" || expr.kind == "array-toSorted") && i == 0) context = expected;
    else if (expr.kind == "array-with" && i == 2) context = array_element(expr.arguments.at(0).type);
    else if (expr.kind == "array-splice" && i >= 3) {
      context = array_element(expr.arguments.at(0).type);
      if (context.empty()) context = dynamic_array_element(expr.arguments.at(0).type);
    }
    else if ((expr.kind == "array-findOr" || expr.kind == "array-findLastOr") && i == 2) {
      context = array_element(expr.arguments.at(0).type);
      if (context.empty()) context = dynamic_array_element(expr.arguments.at(0).type);
    }
    else if ((expr.kind == "array-reduce" || expr.kind == "array-reduceRight" || expr.kind == "dynamic-box-reduce" || expr.kind == "dynamic-box-reduce-right") && i == 2 && is_function_type(expr.arguments.at(1).type)) {
      const auto callback = function_shape(expr.arguments.at(1).type);
      const auto captures = expr.borrowed_array_target.empty() ? expr.arguments.size() - 3 : 0;
      if (callback.parameters.size() == captures + 2 || callback.parameters.size() == captures + 3)
        context = callback.parameters.at(captures);
    }
    else if (expr.kind == "array-slice" && i == 0 && argument.kind == "array-new" && !array_element(expected).empty())
      context = array_type(std::to_string(argument.arguments.size()), array_element(expected));
    else if (expr.kind == "array-concat" && argument.kind == "array-new") {
      if (!dynamic_array_element(expected).empty()) context = expected;
      else if (i > 0 && !dynamic_array_element(expr.arguments.at(0).type).empty()) context = expr.arguments.at(0).type;
      else if (!flat_map_element.empty()) context = flat_map_owning_literal_context(argument, flat_map_element);
      else {
        auto element = array_element(expected);
        if (element.empty() && i > 0) element = array_element(expr.arguments.at(0).type);
        if (!element.empty()) context = array_type(std::to_string(argument.arguments.size()), element);
      }
    }
    else if ((expr.kind == "record-new" || expr.kind == "class-new") && record_type_name(expected)) context = record_field_type(expected, expr.fields.at(i));
    else if (expr.kind == "array-pattern" || expr.kind == "record-pattern") context = expected;
    else if (expr.kind == "float-neighbor") context = i == 0 ? expected : expr.arguments.at(0).type;
    else if (expr.kind == "minmax") context = expected;
    else if (expr.kind != "integer-compare" && expr.kind.rfind("integer-", 0) == 0 && i == 1) context = expr.arguments.at(0).type;
    else if ((expr.kind.rfind("checked-", 0) == 0 || expr.kind.rfind("saturating-", 0) == 0) && i == 1) context = expr.arguments.at(0).type;
    else if (expr.kind == "convert" && (argument.kind == "literal" || argument.kind == "floating-literal")) {
      context = floating_type(expr.text) ? expr.text : literal_fits(argument.text, "i64") ? "i64" : "u64";
    } else if (expr.kind == "unary" && expr.text != "!") {
      // C++ types integer operands independently of the enclosing context.
      // An integer literal keeps type int even under a floating context.
      if (!integer_type(expected) && !(argument.kind == "literal" && floating_type(expected))) context = expected;
    }
    else if (expr.kind == "select" && i != 0) {
      if (flat_map_arm && expected.empty() && !flat_map_element.empty())
        context = flat_map_return_context(argument, flat_map_element, flat_map_owning_fallback, true);
      else if (integer_type(expected) && !integer_parameter_type(expected))
        context.clear();
      else
        context = expected;
    }
    else if (expr.kind == "binary") {
      // Integer operands keep their own C++ types; promotion and the usual
      // arithmetic conversions then select the operation type.
      // An integer literal operand is int even when the result initializes a
      // floating object: `1 / 2` divides integers and only the result converts.
      if (integer_binary(expr.text) && !integer_type(expected) &&
          !(argument.kind == "literal" && floating_type(expected))) context = expected;
      if (i == 1 && expr.text != "<<" && expr.text != ">>") context = expr.arguments.at(0).type;
      if (i == 1 && integer_type(context) && !integer_parameter_type(context) &&
          argument.kind != "update-unit" && !(strict_equality && argument.kind == "literal"))
        context.clear();
      if (i == 1 && (expr.text == "<<" || expr.text == ">>")) context.clear();
    }
    if ((expr.kind == "unary" || expr.kind == "binary") && i == 0 && class_type_name(argument.type)) context.clear();
    if (flat_map_arm || flat_map_concat)
      check_expression(argument, parameters, signatures, context, flat_map);
    else check_expression(argument, parameters, signatures, context);
    if (argument.type == "void") throw std::runtime_error("void call cannot be used as an argument or operand");
    const auto check_operand = [&](Expression& value, const std::string& type) {
      check_expression(value, parameters, signatures, type);
    };
    if (i == 0 && lower_class_operator(expr, parameters, signatures, check_operand)) {
      check_expression(expr, parameters, signatures, expected); return;
    }
    lower_class_boolean_operand(expr, i, signatures, check_operand);
  }
  if (inferred_flat_map_concat && (expr.text == "concat" ||
      std::ranges::any_of(expr.arguments, [](const Expression& piece) { return piece.type.empty(); }))) {
    expr.type.clear();
    return;
  }
  if (expr.kind == "array-len" && expr.arguments.size() == 1 && positional_tuple_type(expr.arguments.front().type))
    expr.kind = "tuple-length";
  if (strict_equality) {
    auto& left = expr.arguments.at(0);
    const auto& right = expr.arguments.at(1);
    if (left.kind == "literal" && left.type != right.type && integer_type(right.type) && !integer_parameter_type(right.type)) {
      check_integer_literal(left.text, right.type);
      left.type = right.type;
    }
    if (left.type != right.type) throw std::runtime_error("strict equality requires matching operand types");
  }
  if (check_tuple_sequence(expr) || check_tuple_transform(expr)) return;
  if (lower_owned_array_comparison(expr) || lower_owned_array_value_access(expr) || lower_map_constructor(expr) || lower_range_snapshot(expr) || lower_range_access(expr) || lower_dynamic_collection(expr) || check_dynamic_extract(expr) || lower_checked_array_access(expr)) return;
  if ((expr.kind == "array-len" || expr.kind == "array-index" || expr.kind == "array-slice") &&
      !expr.arguments.empty() && expr.arguments.at(0).type == "string") {
    expr.kind = expr.kind == "array-len" ? "string-len" : expr.kind == "array-index" ? "string-index" : "string-slice";
  }
  if ((expr.kind == "string-find" || expr.kind == "string-find-last" || expr.kind == "string-includes") &&
      !expr.arguments.empty() && !array_element(expr.arguments.at(0).type).empty()) {
    expr.kind = expr.kind == "string-find" ? "array-index-of" : expr.kind == "string-find-last" ? "array-last-index-of" : "array-includes-value";
    check_array_value_search(expr); return;
  }
  if (expr.kind == "array-len" && !expr.arguments.empty() && !dynamic_array_element(expr.arguments.at(0).type).empty())
    expr.kind = "dynamic-len";
  if (expr.kind == "array-len" && !expr.arguments.empty() && !map_shape(expr.arguments.at(0).type).first.empty()) expr.kind = "map-len";
  if (native_enum_flag_operation(expr.kind)) {
    check_native_enum_flags(expr);
  } else if (expr.kind=="enum-value" || expr.kind=="enum-from-value") {
    check_native_enum(expr);
  } else if (expr.kind == "atomic-new") {
    const auto element = shared_atomic_element(expr.text);
    if (expr.arguments.size() != 1 || expr.arguments.front().type != element)
      throw std::runtime_error("new Atomic<T> requires one value of its payload type");
    expr.type = expr.text; expr.text.clear();
  } else if(expr.kind.rfind("channel-",0)==0) {
    check_channel(expr);
  } else if (expr.kind.rfind("task-", 0) == 0) {
    check_task(expr, expected);
  } else if (expr.kind.rfind("shared-", 0) == 0 || expr.kind.rfind("weak-", 0) == 0) {
    check_shared_box(expr, expected);
  } else if (expr.kind.rfind("complex-", 0) == 0) {
    check_complex_operation(expr);
  } else if (expr.kind.rfind("bounded-", 0) == 0) {
    check_bounded_box(expr, expected);
  } else if (expr.kind.rfind("ref-", 0) == 0) {
    check_reference(expr);
  } else if (expr.kind == "owned-new" || expr.kind == "owned-read" || expr.kind == "owned-write") {
    check_owned_value(expr, expected);
  } else if (map_predicate_operation(expr.kind)) {
    check_map_predicate(expr);
  } else if (expr.kind.rfind("map-", 0) == 0) {
    check_map(expr);
  } else if (dynamic_insert_operation(expr.kind)) {
    check_dynamic_insert(expr);
  } else if (dynamic_remove_range_operation(expr.kind)) {
    check_dynamic_remove_range(expr);
  } else if (dynamic_replace_range_operation(expr.kind)) {
    check_dynamic_replace_range(expr);
  } else if (array_segment_operation(expr.kind)) {
    check_array_segments(expr);
  } else if (array_zip_operation(expr.kind)) {
    check_array_zip(expr);
  } else if (array_set_operation(expr.kind)) {
    check_array_set_operation(expr);
  } else if (expr.kind.rfind("dynamic-", 0) == 0) {
    check_dynamic_array(expr, expected);
  } else if (expr.kind == "template-literal") {
    lower_template_literal(expr);
  } else if (expr.kind.rfind("sequence-", 0) == 0) {
    if (!check_sequence_snapshot(expr)) check_sequence_access(expr);
  } else if (expr.kind.rfind("string-", 0) == 0) {
    check_string_operation(expr);
  } else if (expr.kind.rfind("console-", 0) == 0) {
    check_console_operation(expr);
  } else if (expr.kind == "class-new") {
    if (!class_type_name(expected)) throw std::runtime_error("class construction requires a nominal class type");
    check_record_literal(expr, class_storage_type(expected));
    expr.type = expected;
  } else if (expr.kind == "record-new") {
    check_record_literal(expr, expected);
  } else if (expr.kind == "record-merge") {
    check_record_merge(expr, expected);
  } else if (expr.kind == "record-field") {
    if (native_struct_type(expr.arguments.at(0).type)) {
      if (!expr.type_arguments.empty()) throw std::runtime_error("native struct members do not accept type arguments");
      expr.type = native_struct_field(expr.arguments.at(0).type, expr.text);
      expr.kind = "native-struct-read";
      return;
    }
    if (native_union_type(expr.arguments.at(0).type)) {
      if (!expr.type_arguments.empty()) throw std::runtime_error("native union members do not accept type arguments");
      expr.type = native_union_field(expr.arguments.at(0).type, expr.text);
      expr.kind = "native-union-read";
      return;
    }
    if (lower_collection_property(expr)) return;
    if (lower_class_getter_read(expr, signatures)) {
      check_expression(expr, parameters, signatures, expected); return;
    }
    if (!expr.type_arguments.empty()) throw std::runtime_error("field values do not accept type arguments");
    expr.type = record_field_type(expr.arguments.at(0).type, expr.text);
  } else if (expr.kind == "record-rest") {
    lower_record_rest(expr);
  } else if (expr.kind == "record-pattern") {
    if (!record_type_name(expr.arguments.at(0).type)) throw std::runtime_error("record pattern requires a record value");
    auto value = expr.arguments.at(0); expr = value; return;
  } else if (expr.kind == "array-pattern") {
    check_array_pattern(expr);
  } else if (expr.kind == "array-rest") {
    lower_array_rest(expr);
  } else if (expr.kind == "array-new") {
    check_array_literal(expr, expected);
  } else if (expr.kind == "array-concat") {
    check_array_concat(expr, flat_map_element);
  } else if (expr.kind == "array-flat") {
    check_array_flat(expr);
  } else if (expr.kind == "array-splice") {
    check_array_splice(expr);
  } else if (array_range_edit_operation(expr.kind)) {
    check_array_range_edit(expr);
  } else if (expr.kind == "array-reversed" || expr.kind == "array-with" || expr.kind == "array-sorted") {
    check_array_copy(expr);
  } else if (expr.kind == "array-repeat" || expr.kind == "array-slice") {
    check_array_build(expr);
  } else if (expr.kind.rfind("array-", 0) == 0 && array_algorithm_name(expr.kind.substr(6))) {
    const bool flatten = expr.kind == "array-flatMap" &&
        dynamic_array_element(expr.arguments.at(0).type).empty() &&
        !direct_fixed_flat_map(expr, expected);
    if (flatten) expr.kind = "array-map";
    if (expr.borrowed_array_target.empty()) check_array_algorithm(expr);
    else check_borrowed_array_callback(expr, signatures);
    if (flatten) {
      expr = Expression{"array-flat", "", {expr}};
      check_array_flat(expr);
    }
  } else if (expr.kind == "float-classify") {
    check_floating_classification(expr);
  } else if (expr.kind == "float-to-integer") {
    if (expr.arguments.size() == 1 && integer_type(expr.arguments.front().type)) {
      expr.kind = "integer-convert-checked";
      check_integer_conversion(expr);
    } else check_floating_integer(expr);
  } else if (expr.kind == "float-neighbor") {
    check_floating_neighbor(expr);
  } else if (expr.kind == "float-math") {
    check_floating_math(expr);
  } else if (expr.kind == "integer-compare" || expr.kind == "integer-in-range") {
    check_integer_comparison(expr);
  } else if (expr.kind == "integer-convert-checked" || expr.kind == "integer-convert-saturating") {
    check_integer_conversion(expr);
  } else if (expr.kind == "integer-bit-ceil-checked" || expr.kind == "integer-align-up" || expr.kind == "integer-align-down" || expr.kind == "integer-is-aligned") {
    check_integer_alignment(expr);
  } else if (expr.kind == "integer-midpoint" || expr.kind == "integer-try-gcd" || expr.kind == "integer-try-lcm") {
    check_integer_number_theory(expr);
  } else if (expr.kind.rfind("integer-", 0) == 0) {
    check_integer_safe(expr);
  } else if (expr.kind.rfind("checked-", 0) == 0) {
    check_checked_arithmetic(expr);
  } else if (expr.kind.rfind("saturating-", 0) == 0) {
    check_saturating_arithmetic(expr);
  } else if (expr.kind == "runtime-assert") {
    if (expr.arguments.size() != 1 || expr.arguments.at(0).type != "bool") throw std::runtime_error("assert requires one boolean condition");
    expr.type = "bool"; expr.text.clear();
  } else if (expr.kind == "static-assert") {
    check_static_assertion(expr);
  } else if (expr.kind == "bytes-encode-le" || expr.kind == "bytes-encode-be" || expr.kind == "bytes-decode-le" || expr.kind == "bytes-decode-be") {
    check_byte_order(expr);
  } else if (expr.kind == "bit-cast") {
    if (check_aggregate_bit_cast(expr)) return;
    const auto width = bit_cast_width(expr.text);
    if (expr.text == "bool" && expr.arguments.at(0).type != "bool")
      throw std::runtime_error("bitCast to boolean requires a boolean source");
    if (width == 0 || width != bit_cast_width(expr.arguments.at(0).type)) throw std::runtime_error("bitCast requires same-sized integers, float32/float64 or fixed uint8 arrays");
    expr.type = expr.text;
  } else if (expr.kind == "array-index") {
    if (!map_shape(expr.arguments.at(0).type).first.empty()) throw std::runtime_error("Map indexing requires mapGet, which returns {ok,value}");
    if (!dynamic_array_element(expr.arguments.at(0).type).empty())
      throw std::runtime_error("Array indexing requires arrayRead, which returns {ok,value}");
    if (positional_tuple_type(expr.arguments.at(0).type)) {
      expr.kind = "record-field";
      expr.text = tuple_index_field(expr.arguments.at(0).type, expr.arguments.at(1));
      expr.arguments.resize(1);
      expr.type = record_field_type(expr.arguments.at(0).type, expr.text);
      return;
    }
    check_array_index(expr.arguments.at(0).type, expr.arguments.at(1));
    expr.type = array_element(expr.arguments.at(0).type);
    lower_native_struct_array_read(expr);
  } else if (expr.kind == "array-len") {
    if (array_element(expr.arguments.at(0).type).empty()) throw std::runtime_error("len requires an array");
    expr.type = "i64";
  } else if (expr.kind == "minmax") {
    check_minmax(expr, expected);
  } else if (expr.kind == "bit-count") {
    if (!expr.type_arguments.empty() || expr.arguments.size() != 1 || (!unsigned_integer_type(expr.arguments.at(0).type) && !native_enum_type(expr.arguments.at(0).type)))
      throw std::runtime_error("bit count requires one unsigned integer or unsignedInteger parameter and no type arguments");
    expr.type = "i64";
  } else if (expr.kind == "bit-transform") {
    check_bit_transform(expr);
  } else if (expr.kind == "bit-shape") {
    check_bit_shape(expr);
  } else if (expr.kind == "convert") {
    if (expr.arguments.size() == 1) lower_unscoped_enum(expr.arguments.front(), "");
    check_numeric_conversion(expr);
  } else if (expr.kind == "select") {
    if (expr.arguments.at(0).type != "bool") throw std::runtime_error("conditional expression requires a boolean condition");
    convert_conditional_arithmetic(expr.arguments.at(1), expr.arguments.at(2), expected);
    if (flat_map_selection && flat_map->infer_element &&
        flat_map_array_operand(expr.arguments.at(1)) && flat_map_array_operand(expr.arguments.at(2))) {
      expr.type.clear();
      return;
    }
    expr.type = expr.arguments.at(1).type;
    if (expr.type != expr.arguments.at(2).type &&
        (!flat_map_selection || !join_flat_map_conditional(expr, flat_map_element)))
      throw std::runtime_error("conditional expression branch type mismatch");
  } else if (expr.kind == "call") {
    const auto& signature = signatures.at(expr.text);
    if (expr.type_arguments.size() < signature.type_parameters.size()) {
      const auto inferred = generic_argument_evidence(signature, expr.arguments,
          expr.arguments.size(), expr.type_arguments);
      expr.type_arguments = resolve_generic_arguments(signature, expr.type_arguments, inferred);
      expr.type = specialize_type(signature.result, signature, expr.type_arguments);
    }
    for (const auto& type : expr.type_arguments) {
      if (!shared_atomic_element(type).empty()) throw std::runtime_error("Atomic generic specialization is not connected");
      if(!channel_element(type).empty()) throw std::runtime_error("Channel generic specialization is not connected");
      if (!task_element(type).empty()) throw std::runtime_error("Task generic specialization is not connected");
      if (shared_reference_type(type)) throw std::runtime_error("shared/weak generic specialization is not connected");
    }
    const auto& expected = signatures.at(expr.text).parameters;
    for (std::size_t i = 0; i < expr.arguments.size(); ++i) {
      const auto target = specialize_type(expected.at(i).type, signature, expr.type_arguments);
      auto& argument = expr.arguments.at(i);
      // Arguments copy-initialize their parameters; alias parameters bind
      // storage and keep exact types.
      if (expected.at(i).cpp_alias.empty()) convert_implicitly(argument, target);
      if (argument.type != target) throw std::runtime_error("call argument type mismatch: " + expr.text);
    }
    mark_owned_method_snapshots(expr, signature);
    mark_borrowed_call_snapshots(expr, signature);
    if (expr.arguments.size() < expected.size()) expr.text = default_adapter_name(expr.text, expr.arguments.size() - signatures.at(expr.text).captures.size());
  } else if (expr.kind == "decision-boolean") {
    auto value = std::move(expr.arguments.at(0));
    lower_unscoped_enum(value, "bool");
    if (value.type == "bool") { expr = std::move(value); return; }
    const bool floating = floating_type(value.type);
    if (!floating && (!integer_type(value.type) || integer_parameter_type(value.type)))
      throw std::runtime_error(expr.text + " requires boolean, integer or floating-point type");
    Expression zero{floating ? "floating-literal" : "literal", "0", {}, value.type};
    expr.kind = "binary";
    expr.text = "!=";
    expr.type = "bool";
    expr.arguments.at(0) = std::move(value);
    expr.arguments.push_back(std::move(zero));
  } else if (expr.kind == "unary") {
    promote_enum_unary(expr);
    expr.type = expr.text == "!" ? "bool" : expr.arguments.at(0).type;
    if (expr.arguments.at(0).type != expr.type || (expr.text != "!" &&
        !(integer_type(expr.type) || ((floating_type(expr.type) || complex_type(expr.type) || expr.type.rfind("parameter-number:", 0) == 0 || expr.type.rfind("parameter-floating:", 0) == 0) && (expr.text == "+" || expr.text == "-")))))
      throw std::runtime_error("invalid unary operand");
    diagnose_constant_integer_operation(expr);
  } else if (expr.kind == "binary") {
    if (!strict_equality) promote_integer_operands(expr);
    auto& lhs = expr.arguments.at(0);
    const auto right = expr.arguments.at(1).type;
    const bool shift = expr.text == "<<" || expr.text == ">>";
    if (!shift && (lhs.kind == "literal" || lhs.kind == "floating-literal") && floating_type(right)) {
      check_floating_literal(lhs.text, right); lhs.kind = "floating-literal"; lhs.type = right;
    } else if (!shift && lhs.kind == "literal" && integer_type(right)) {
      check_integer_literal(lhs.text, right); lhs.type = right;
    }
    const auto left = lhs.type;
    if (!shared_atomic_element(left).empty() || !shared_atomic_element(right).empty())
      throw std::runtime_error("Atomic handles require atomicHas for presence checks");
    if (native_enum_type(left) || native_enum_type(right)) {
      if (left!=right || (expr.text!="==" && expr.text!="!=" && expr.text!="<" && expr.text!="<=" && expr.text!=">" && expr.text!=">=")) throw std::runtime_error("native enum comparison requires matching identities; arithmetic requires enumValue");
      expr.type="bool";return;
    }
    if (shared_reference_type(left) || shared_reference_type(right)) throw std::runtime_error("shared/weak identity requires sharedEqual/weakEqual");
    if (left == "string" || right == "string") {
      if (left != right || (expr.text != "+" && expr.text != "==" && expr.text != "!=" && expr.text != "<" && expr.text != "<=" && expr.text != ">" && expr.text != ">=")) throw std::runtime_error("strings require matching operands and concatenation or comparison operators");
      const auto op = expr.text;
      expr.kind = op == "+" ? "string-concat" : op == "==" ? "string-equal" : op == "!=" ? "string-not-equal" :
                  op == "<" ? "string-less" : op == "<=" ? "string-less-equal" : op == ">" ? "string-greater" : "string-greater-equal";
      check_string_operation(expr); return;
    }
    if (is_function_type(left) || is_function_type(right)) throw std::runtime_error("function binary operators are not supported");
    if (!map_shape(left).first.empty() || !map_shape(right).first.empty()) throw std::runtime_error("Map binary operators are not supported");
    if (!dynamic_array_element(left).empty() || !dynamic_array_element(right).empty())
      throw std::runtime_error("dynamic array binary operators are not supported");
    if (record_type_name(left) || record_type_name(right) || !array_element(left).empty() || !array_element(right).empty()) {
      if (left != right || (expr.text != "==" && expr.text != "!="))
        throw std::runtime_error("aggregate comparison requires matching shapes and equality operators");
      if (!comparable_value_type(left)) throw std::runtime_error("aggregate equality requires comparable value leaves");
      expr.type = "bool"; return;
    }
    if (shift) {
      if (!integer_type(left) || !integer_type(right)) throw std::runtime_error("shift operands must be integers");
      expr.type = left;
      diagnose_constant_integer_operation(expr);
      return;
    }
    if (left != right) throw std::runtime_error("binary operand type mismatch");
    if (complex_type(left)) {
      if (floating_arithmetic(expr.text)) expr.type = left;
      else if (expr.text == "==" || expr.text == "!=") expr.type = "bool";
      else throw std::runtime_error("complex operands require arithmetic or equality operators");
      return;
    }
    if (floating_type(left)) {
      if (floating_arithmetic(expr.text)) expr.type = left;
      else if (expr.text == "==" || expr.text == "!=" || expr.text == "<" || expr.text == "<=" || expr.text == ">" || expr.text == ">=") expr.type = "bool";
      else throw std::runtime_error("floating operands require arithmetic or comparison operators");
      return;
    }
    if (left.rfind("parameter-number:", 0) == 0 || left.rfind("parameter-floating:", 0) == 0) {
      if (floating_arithmetic(expr.text)) expr.type = left;
      else if (expr.text == "==" || expr.text == "!=" || expr.text == "<" || expr.text == "<=" || expr.text == ">" || expr.text == ">=") expr.type = "bool";
      else throw std::runtime_error("number/floating parameters support arithmetic or comparison operators only");
      return;
    }
    if (left.rfind("parameter-ordered:", 0) == 0) {
      if (expr.text != "==" && expr.text != "!=" && expr.text != "<" && expr.text != "<=" && expr.text != ">" && expr.text != ">=")
        throw std::runtime_error("ordered parameters support comparison operators only");
      expr.type = "bool"; return;
    }
    if (expr.text == "==" || expr.text == "!=") {
      if (left.rfind("parameter:", 0) == 0 || right.rfind("parameter:", 0) == 0)
        throw std::runtime_error("generic equality requires an integer or comparable constraint");
      expr.type = "bool";
    }
    else if (expr.text == "&&" || expr.text == "||") {
      if (left != "bool") throw std::runtime_error("logical operand must be boolean");
      expr.type = "bool";
    } else {
      if (!integer_type(left)) throw std::runtime_error("numeric operand must be an integer");
      expr.type = integer_binary(expr.text) ? left : "bool";
      diagnose_constant_integer_operation(expr);
    }
  }
}
struct ReturnCheck {
  std::string type;
  bool infer = false;
  bool expression_arrow = false;
  std::string flat_map_element = {};
  bool flat_map_owning_fallback = false;
  bool join_flat_map_chunks = false;
  bool infer_flat_map_element = false;
  // A result type taken from a callback context is not a declared result:
  // like a C++ lambda without a trailing return type, its returns are not
  // converted to it.
  bool contextual = false;

  void accept(const std::string& observed) {
    if (infer_flat_map_element) return;
    if (infer && type.empty()) { type = observed; return; }
    if (type == observed) return;
    if (join_flat_map_chunks && compatible_flat_map_chunks(type, observed, flat_map_element)) {
      type = dynamic_array_type(flat_map_element);
      return;
    }
    if (infer) throw std::runtime_error("inconsistent arrow return types: " + type + " and " + observed);
    if (observed == "void") throw std::runtime_error("value-returning function requires a return value");
    throw std::runtime_error("return type mismatch");
  }
};
bool check_statements(std::vector<Statement>& body, Scope scope,
                      Signatures& signatures, ReturnCheck& result,
                      std::size_t& ordinal, std::set<std::string> declared = {}, bool in_loop = false, bool in_switch = false) {
  // Lexical bindings shadow outer names throughout their block, including
  // before initialization. Predeclare them to enforce the temporal dead zone.
  for (const auto& s : body) if (s.kind == "let" || s.kind == "const") {
    if (!declared.insert(s.name).second) throw std::runtime_error("duplicate local: " + s.name);
    scope[s.name] = Binding{s.type, s.kind == "const", "local_" + std::to_string(ordinal++), false};
  }
  bool returned = false;
  for (auto& s : body) {
    if (returned) throw std::runtime_error("unreachable statement after control transfer");
    lower_class_static_write(s, scope, signatures,
        [&](Expression& value, const std::string& expected) { check_expression(value, scope, signatures, expected); });
    if (s.kind == "throw") {
      check_expression(s.value, scope, signatures, "i64");
      if (s.value.type != "i64") throw std::runtime_error("throw requires an int64 error code");
      returned = true; continue;
    }
    if (s.kind == "try") {
      check_statements(s.body, scope, signatures, result, ordinal, {}, in_loop, in_switch);
      auto handler = scope;
      const auto name = s.name;
      s.name = "catch_" + std::to_string(ordinal++);
      handler[name] = Binding{"i64", false, s.name, true};
      check_statements(s.alternative, handler, signatures, result, ordinal, {name}, in_loop, in_switch);
      returned = !falls_through(s); continue;
    }
    if (s.kind == "trap") { returned = true; continue; }
    if (s.kind == "block") { returned = check_statements(s.body, scope, signatures, result, ordinal, {}, in_loop, in_switch); continue; }
    if (s.kind == "break" || s.kind == "continue") {
      if (!in_loop && !(s.kind == "break" && in_switch)) throw std::runtime_error(s.kind + " requires an enclosing loop or eligible switch");
      returned = true; continue;
    }
    if (s.kind == "return" && s.value.kind.empty()) {
      result.accept("void");
      returned = true; continue;
    }
    if (s.kind == "cpp-delete") {
      const auto found = scope.find(s.name);
      if (found == scope.end() || !found->second.cpp_pointer || !found->second.initialized)
        throw std::runtime_error("delete requires a live CppPtr");
      s.name = found->second.symbol;
      found->second.initialized = false;
      continue;
    }
    if (s.kind == "let" && s.value.kind.empty() && native_union_type(s.type)) {
      auto& binding = scope.at(s.name);
      binding.initialized = true;
      s.name = binding.symbol;
      continue;
    }
    std::string expected;
    if (!s.cpp_alias.empty()) {
      check_local_alias(s, scope, [&](Expression& value, const std::string& context) {
        check_expression(value, scope, signatures, context);
      });
    }
    const bool pointer_store = lower_pointer_store(s, scope);
    if ((s.kind == "array-set" || s.kind == "array-update") && scope.count(s.name))
      lower_tuple_index_write(s, scope.at(s.name).type);
    if (s.kind == "value-set" || s.kind == "value-update") {
      if (!scope.count(s.name)) throw std::runtime_error("unknown value target: " + s.name);
      const auto binding = scope.at(s.name);
      if (!binding.initialized || (binding.constant && !pointer_store)) throw std::runtime_error("value target must be initialized and mutable");
      if (native_struct_type(binding.type) || native_struct_array_type(binding.type)) {
        lower_native_struct_assignment(s, Expression{"name", binding.symbol, {}, binding.type},
            [&](Expression& value, const std::string& member) { check_expression(value, scope, signatures, member); });
        continue;
      }
      if (native_union_type(binding.type)) {
        lower_native_union_assignment(s, Expression{"name", binding.symbol, {}, binding.type},
            [&](Expression& value, const std::string& member) { check_expression(value, scope, signatures, member); });
        continue;
      }
      if (lower_nested_class_setter(s,binding,signatures,ordinal,[&](Expression& index){check_expression(index,scope,signatures);})) {
        check_statements(s.body,scope,signatures,result,ordinal,{},in_loop,in_switch);
        continue;
      }
      if (lower_class_setter_write(s,binding,signatures,ordinal,[&](Expression& value,const std::string& expected){check_expression(value,scope,signatures,expected);})) {
        if (s.kind == "block") check_statements(s.body,scope,signatures,result,ordinal,{},in_loop,in_switch);
        continue;
      }
      auto element = binding.type;
      for (auto& step : s.path) {
        if (!step.field.empty()) {
          check_class_field_write(element, step.field, signatures);
          element = record_field_type(element, step.field);
        }
        else {
          check_expression(step.index, scope, signatures);
          if (positional_tuple_type(element)) {
            step.field = tuple_index_field(element, step.index);
            step.index = Expression{};
            element = record_field_type(element, step.field);
          } else {
            check_array_index(element, step.index); element = array_element(element);
          }
        }
      }
      const bool shift = s.operation == "<<" || s.operation == ">>";
      check_expression(s.value, scope, signatures,
          shift ? "" : s.kind == "value-update" ? copy_argument_context(s.value, element) : element);
      if (s.kind == "value-update") {
        convert_compound_update_operand(s.value, element, s.operation);
        check_value_update(s, element);
      }
      else if (!convert_implicitly(s.value, element)) throw std::runtime_error("field write type mismatch");
      s.type = binding.type; s.name = binding.symbol; continue;
    }
    if (s.kind == "array-set" || s.kind == "array-update") {
      if (!scope.count(s.name)) throw std::runtime_error("unknown array target: " + s.name);
      const auto binding = scope.at(s.name);
      if (!binding.initialized || (binding.constant && !pointer_store)) throw std::runtime_error("array target must be initialized and mutable");
      check_expression(s.index, scope, signatures);
      check_array_index(binding.type, s.index);
      auto element = array_element(binding.type);
      for (auto& index : s.indices) {
        check_expression(index, scope, signatures);
        check_array_index(element, index);
        element = array_element(element);
      }
      const bool shift = s.operation == "<<" || s.operation == ">>";
      check_expression(s.value, scope, signatures,
          shift ? "" : s.kind == "array-update" ? copy_argument_context(s.value, element) : element);
      s.type = binding.type;
      if (binding.c_array && element.starts_with("array:"))
        throw std::runtime_error("C array rows cannot be assigned as a whole");
      if (s.kind == "array-update") {
        convert_compound_update_operand(s.value, element, s.operation);
        check_array_update(s);
      }
      else if (!convert_implicitly(s.value, element)) throw std::runtime_error("array write type mismatch");
      s.name = binding.symbol; continue;
    }
    lower_saved_rest_function(s, scope, signatures);
    lower_bound_value_method(s, scope, signatures, ordinal,
        [&](Expression& receiver) { check_expression(receiver, scope, signatures); });
    lower_bound_callable_alias(s, scope, signatures);
    copy_callable_default_alias(s, scope);
    lower_bound_capture(s, scope, signatures);
    if (s.kind == "return") {
      if (!result.infer) expected = result.type;
      else if (!result.flat_map_element.empty())
        expected = flat_map_return_context(s.value, result.flat_map_element,
            result.flat_map_owning_fallback, result.join_flat_map_chunks);
    } else if ((s.kind == "let" || s.kind == "const") && s.cpp_alias != "base") expected = s.type;
    else if (s.kind == "assign" && scope.count(s.name)) expected = scope.at(s.name).type;
    if (s.kind == "assign" && !s.operation.empty() && scope.count(s.name) && class_type_name(scope.at(s.name).type))
      throw std::runtime_error("class compound/increment operators require separate declarations and are not supported yet");
    const bool discarded_method = s.kind == "discard" && s.value.kind == "member-call";
    if (s.kind == "return" && (result.join_flat_map_chunks || result.infer_flat_map_element)) {
      const FlatMapExpressionContext context{result.flat_map_element, result.flat_map_owning_fallback,
          result.infer_flat_map_element};
      check_expression(s.value, scope, signatures, expected, &context);
    }
    // Native alias initializers have already been type-checked.
    else if (s.cpp_alias.empty() || s.cpp_alias == "base")
      check_expression(s.value, scope, signatures, expected);
    // Declarations, simple assignments and returns to a declared result use
    // copy-initialization conversions. A compound assignment converts its
    // operation result instead, and a contextual arrow result is not a
    // conversion target, so only an enum operand is lowered there.
    if (!expected.empty() && s.cpp_alias.empty()) {
      if ((s.kind == "assign" && !s.operation.empty()) || (s.kind == "return" && result.contextual))
        lower_unscoped_enum(s.value, expected);
      else convert_implicitly(s.value, expected);
    }
    if (s.koichiro_arena || s.koichiro_arena_alloc) {
      const auto element = dynamic_array_element(s.value.type);
      if (s.value.kind != "dynamic-new" || element == "bool" || !managed_scalar_payload_type(element))
        throw std::runtime_error("Koichiro arena annotations require one numeric Array literal declaration");
    }
    if (s.koichiro_variant && (s.value.kind != "dynamic-read" || s.value.arguments.size() != 2 ||
        !managed_scalar_payload_type(dynamic_array_element(s.value.arguments.at(0).type))))
      throw std::runtime_error("@variant requires a single local declaration initialized by a scalar Array read");
    if (s.koichiro_goto_noreturn && s.value.kind != "runtime-assert")
      throw std::runtime_error("@goto_noreturn requires trap() or a standalone assert(...)");
    if (s.koichiro_adopts && (s.value.kind != "dynamic-box-push" || s.value.arguments.size() != 2 ||
        s.value.arguments.at(1).kind != "owned-new"))
      throw std::runtime_error("@adopts requires a push of a freshly constructed Box");
    if (s.koichiro_goto_finally && (s.value.kind != "dynamic-box-insert" || s.value.arguments.size() != 3 ||
        s.value.arguments.at(2).kind != "owned-new"))
      throw std::runtime_error("@goto_finally requires an indexed insertion of a freshly constructed Box");
    retain_callable_defaults(s, scope, signatures);
    retain_nonnull_callable(s, scope);
    if (s.kind == "defer") {
      if (s.value.kind != "call" || s.value.type != "void")
        throw std::runtime_error("defer requires a direct void call");
      for (const auto& a : s.value.arguments)
        if (!deferred_snapshot_type(a.type))
          throw std::runtime_error("defer requires independent copyable value snapshots without capabilities");
      continue;
    }
    if (s.kind == "discard") {
      if (discarded_method && (s.value.kind == "map-set" || s.value.kind == "map-delete"))
        throw std::runtime_error(std::string(s.value.kind == "map-set" ? "Map.set" : "Map.delete") +
                                 " returns an updated map. Assign or return the result.");
      if (!call_expression(s.value)) throw std::runtime_error("call statement requires a function call");
      continue;
    }
    if (s.kind == "return" && result.expression_arrow && s.value.type == "void" && call_expression(s.value)) {
      result.accept("void");
      s.kind = "discard";
      continue;
    }
    if (s.value.type == "void") throw std::runtime_error("void call cannot be used as a value");
    if (s.kind == "return") {
      result.accept(s.value.type);
      returned = true;
    } else if (s.kind == "let" || s.kind == "const") {
      if (s.koichiro_mem && s.value.kind != "owned-new")
        throw std::runtime_error("@mem requires a declaration initialized with box(...)");
      if (s.koichiro_escapes && s.value.kind != "owned-new")
        throw std::runtime_error("@escapes requires a single local declaration initialized with box(...)");
      if (s.koichiro_allocator && s.value.kind != "owned-new")
        throw std::runtime_error("@allocator requires a declaration initialized with box(...)");
      if (s.koichiro_copy) {
        const auto type = s.value.type;
        const auto payload = owned_value_element(type);
        if (payload.empty()) throw std::runtime_error("@copy requires a Box initializer");
        Expression read{"owned-read", "", {std::move(s.value)}};
        read.type = payload;
        s.value = Expression{"owned-new", "", {std::move(read)}};
        s.value.type = type;
      }
      if (s.type.empty()) s.type = s.value.type;
      if (s.cpp_alias != "base" && s.type != s.value.type) throw std::runtime_error("initializer type mismatch");
      if (!s.koichiro_call_targets.empty()) {
        if (!is_function_type(s.type) || s.value.kind != "function-ref" || !s.value.type_arguments.empty())
          throw std::runtime_error("@calls requires a callback initialized with a direct named function");
        for (auto& target : s.koichiro_call_targets) {
          check_expression(target, scope, signatures, s.type);
          if (target.kind != "function-ref" || !target.type_arguments.empty() || target.type != s.type)
            throw std::runtime_error("@calls requires named functions with the declared callback signature");
        }
      }
      if (!reference_element(s.type).empty() && s.kind != "const") throw std::runtime_error("Ref locals require const bindings");
      auto& binding = scope.at(s.name);
      binding.type = s.type; binding.initialized = true;
      s.name = binding.symbol;
    } else if (s.kind == "assign") {
      if (!scope.count(s.name)) throw std::runtime_error("unknown assignment target: " + s.name);
      const auto binding = scope.at(s.name);
      if (!binding.initialized) throw std::runtime_error("assignment before initialization: " + s.name);
      s.type = binding.type;
      if (binding.c_array) throw std::runtime_error("C arrays cannot be assigned as a whole");
      if (binding.constant && !pointer_store) throw std::runtime_error("assignment to const: " + s.name);
      // [expr.ass]/6: E1 op= E2 computes E1 op E2 in the promoted operation
      // type and converts the result back to the type of E1.
      if (!s.operation.empty()) convert_compound_result(s.value, binding.type);
      if (binding.type != s.value.type) throw std::runtime_error("assignment type mismatch");
      s.name = binding.symbol;
    } else if (s.kind == "switch") {
      if (complex_type(s.value.type)) throw std::runtime_error("complex switch subjects are not supported");
      if (floating_type(s.value.type)) throw std::runtime_error("floating switch subjects are not supported");
      if (!array_element(s.value.type).empty() || is_function_type(s.value.type) || record_type_name(s.value.type)) throw std::runtime_error("switch requires a scalar subject");
      s.value = promote_switch_subject(std::move(s.value));
      bool has_default = false;
      std::set<std::string> constants;
      for (std::size_t i = 0; i < s.cases.size(); ++i) {
        auto& c = s.cases.at(i);
        if (c.is_default) {
          if (has_default) throw std::runtime_error("duplicate switch default");
          has_default = true;
        } else {
          check_expression(c.value, scope, signatures, s.value.type);
          c.value = convert_switch_case(std::move(c.value), s.value.type);
          if (c.value.type != s.value.type) throw std::runtime_error("switch case type mismatch");
          if (c.value.kind == "literal" || c.value.kind == "boolean" || c.value.kind == "string-literal") {
            const auto key = c.value.text == "-0" ? "0" : c.value.text;
            if (!constants.insert(key).second) throw std::runtime_error("duplicate switch constant");
          }
        }
        const bool stops = check_statements(c.body, scope, signatures, result, ordinal, {}, in_loop, true);
        c.fallthrough = !stops && i + 1 < s.cases.size();
      }
      returned = !falls_through(s);
    } else if (s.is_loop()) {
      if (s.value.type != "bool") throw std::runtime_error(s.kind + " condition must be boolean");
      if (s.kind == "for") check_statements(s.alternative, scope, signatures, result, ordinal, {}, true);
      check_statements(s.body, scope, signatures, result, ordinal, {}, true);
      // A loop can execute zero times. Body transfers terminate only that
      // body's path, not the enclosing function or an outer loop.
    } else if (s.kind == "if") {
      if (s.value.type != "bool") throw std::runtime_error("if condition must be boolean");
      const bool left = check_statements(s.body, scope, signatures, result, ordinal, {}, in_loop, in_switch);
      const bool right = check_statements(s.alternative, scope, signatures, result, ordinal, {}, in_loop, in_switch);
      returned = left && right;
    } else { throw std::runtime_error("unsupported statement"); }
  }
  expand_bound_callable_snapshots(body);
  return returned;
}
void check_module_constants(Signatures& signatures) {
  for (const auto& name : module_constant_order(signatures)) {
    auto& signature = signatures.at(name);
    check_expression(signature.constant_value, Scope{}, signatures, signature.result);
    convert_module_constant_initializer(signature.constant_value, signature.result);
    if (signature.constant_value.type != signature.result)
      throw std::runtime_error("module constant initializer type mismatch: " + name);
    signature.constant_value = fold_module_constant(signature.constant_value);
  }
}
}
Expression check_module_constant_value(const Function& declaration, checking::Signatures& signatures) {
  auto expression = declaration.constant_value;
  check_expression(expression, checking::Scope{}, signatures, declaration.result_type);
  convert_module_constant_initializer(expression, declaration.result_type);
  if (expression.type != declaration.result_type)
    throw std::runtime_error("module constant initializer type mismatch: " + declaration.name);
  return fold_module_constant(expression);
}
std::string check_constant_extent_value(Expression value, checking::Signatures& signatures) {
  check_expression(value, checking::Scope{}, signatures);
  return std::to_string(constant_bound(value, 0, 4096));
}
std::string check_constant_alignment_value(Expression value, checking::Signatures& signatures) {
  check_expression(value, checking::Scope{}, signatures);
  if (!integer_type(value.type)) throw std::runtime_error("alignas requires an integer constant");
  const auto folded = constant_shape_value(value);
  std::uint64_t alignment = 0;
  const auto end = folded.text.data() + folded.text.size();
  const auto parsed = std::from_chars(folded.text.data(), end, alignment);
  if (parsed.ec != std::errc{} || parsed.ptr != end || (alignment != 0 && (alignment & (alignment - 1)) != 0))
    throw std::runtime_error("alignas requires zero or a positive power of two");
  return std::to_string(alignment);
}
std::string checking::check_inferred_arrow_body(std::vector<Statement>& body, Scope scope,
    Signatures& signatures, const Signature& signature, bool expression_body, const std::string& expected_result,
    bool contextual_result) {
  if (expression_body && expected_result == "void")
    body.back() = lower_call_statement(std::move(body.back().value));
  ReturnCheck result{expected_result, expected_result.empty(), expression_body};
  result.contextual = contextual_result;
  if (result.infer) {
    const auto& destination = signature.contextual_flat_map_destination;
    result.flat_map_element = dynamic_array_element(destination);
    result.join_flat_map_chunks = !result.flat_map_element.empty();
    result.flat_map_owning_fallback = signature.contextual_flat_map_owning_fallback;
    result.infer_flat_map_element = signature.infer_flat_map_element;
    if (!result.join_flat_map_chunks) result.flat_map_element = array_element(destination);
  }
  std::set<std::string> declared;
  for (const auto& parameter : signature.parameters) declared.insert(parameter.name);
  std::size_t ordinal = signature.parameters.size();
  const bool terminated = check_statements(body, std::move(scope), signatures, result, ordinal, std::move(declared));
  if (result.infer_flat_map_element)
    result.type = resolve_inferred_flat_map_returns(body, [&](Expression& value, const std::string& expected) {
      check_expression(value, Scope{}, signatures, expected);
    });
  if (result.type.empty()) return "void";
  if (!terminated && result.type != "void")
    throw std::runtime_error("inferred value-returning arrow may exit without returning");
  if ((result.join_flat_map_chunks || result.infer_flat_map_element) && !dynamic_array_element(result.type).empty())
    lower_flat_map_returns(body, result.type);
  return result.type;
}
void check(std::vector<Function>& functions, const std::string& entry, bool require_exports) {
  check_library_exports(functions, entry.empty(), require_exports);
  Signatures all_signatures;
  for (auto& fn : functions) {
    if (fn.value_method && (fn.parameters.empty() || fn.parameters.front().name != "this" || fn.c_export))
      throw std::runtime_error("invalid value method declaration: " + fn.name);
    if (!all_signatures.emplace(fn.name, Signature{fn.parameters, fn.result_type, fn.name == entry, {}, fn.global_constant, fn.constant_value, fn.value_method, fn.value_method_name}).second) throw std::runtime_error("duplicate function or module constant: " + fn.name);
    all_signatures.at(fn.name).type_parameters = fn.type_parameters;
    all_signatures.at(fn.name).rest_parameter = fn.rest_parameter;
    all_signatures.at(fn.name).type_parameter_constraints = fn.type_parameter_constraints;
    all_signatures.at(fn.name).type_parameter_defaults = fn.type_parameter_defaults;
    if (fn.local_arrow && (fn.result_type.empty() || fn.contextual_arrow_parameters)) {
      all_signatures.at(fn.name).inferred_arrow.emplace(fn);
      all_signatures.at(fn.name).result.clear();
    }
    check_type_parameter_defaults(all_signatures.at(fn.name));
    if (!fn.type_parameters.empty() && (fn.name == entry || fn.public_export || fn.c_export ||
        (fn.class_member && !supports_static_method_generics(fn) && !supports_instance_method_generics(fn))))
      throw std::runtime_error("generic function cannot be entry/exported/member: " + fn.name);
    if (!fn.type_parameters.empty()) {
      for (const auto& parameter : fn.parameters)
        if (!supported_generic_signature_type(parameter.type))
          throw std::runtime_error("generic parameters require supported array or provably copyable record positions: " + fn.name);
      if (!fn.result_type.empty() && !supported_generic_signature_type(fn.result_type))
        throw std::runtime_error("generic results require supported array or provably copyable record positions: " + fn.name);
    }
    all_signatures.at(fn.name).function_overload_name = fn.function_overload_name;
    all_signatures.at(fn.name).class_member = fn.class_member;
    all_signatures.at(fn.name).constructor_snapshot = fn.constructor_snapshot;
    all_signatures.at(fn.name).class_getter = fn.class_getter;
    all_signatures.at(fn.name).class_setter = fn.class_setter;
    all_signatures.at(fn.name).class_static_getter = fn.class_static_getter;
    all_signatures.at(fn.name).class_readonly_fields.insert(fn.class_readonly_fields.begin(), fn.class_readonly_fields.end());
  }
  check_module_constants(all_signatures);
  check_class_accessor_pairs(all_signatures);
  check_class_static_accessor_pairs(all_signatures);
  if (!entry.empty()) {
  const auto selected = all_signatures.find(entry);
  if (selected == all_signatures.end() || selected->second.global_constant || !selected->second.parameters.empty()) throw std::runtime_error("entry must name a zero-argument function");
  if (entry == "main" && selected->second.result != "void") throw std::runtime_error("main entry must return void");
  if (entry != "main" && selected->second.result == "void") throw std::runtime_error("result entry requires a value result");
  if (selected->second.result == "string") throw std::runtime_error("string entry cannot cross the executable C ABI");
  if (!array_element(selected->second.result).empty() || !dynamic_array_element(selected->second.result).empty() || !map_shape(selected->second.result).first.empty()) throw std::runtime_error("entry requires a scalar result");
  if (is_function_type(selected->second.result)) throw std::runtime_error("entry requires a scalar result");
  if (record_type_name(selected->second.result) || is_tagged_union_type(selected->second.result) || native_union_type(selected->second.result))
    throw std::runtime_error("entry requires a scalar result");
  }
  const auto check_body = [&](Function& fn) {
    if (fn.global_constant) return;
    auto signatures = source_visible_signatures(fn, functions, all_signatures);
    const bool inferred_arrow = fn.local_arrow && (fn.result_type.empty() || fn.contextual_arrow_parameters);
    if (fn.result_type.empty()) {
      fn.result_type = signatures.at(fn.name).result;
      if (!inferred_arrow && fn.result_type == "void") fn.body.back().kind = "discard";
    }
    fn.parameters = signatures.at(fn.name).parameters;
    if (!fn.foreign_cpp.empty() && (fn.name == entry || fn.public_export))
      throw std::runtime_error("C++ import cannot be the entry or a direct export");
    if (!fn.default_target.empty()) {
      std::vector<Expression> captures;
      const auto& signature = signatures.at(fn.name);
      for (std::size_t i = 0; i < signature.captures.size(); ++i)
        captures.push_back(Expression{"name", signature.parameters.at(i).name, {}});
      auto& call = fn.body.back().value;
      call.arguments.insert(call.arguments.begin(), captures.begin(), captures.end());
    }
    Scope parameters;
    std::set<std::string> declared;
    std::map<std::string, std::string> lowered_minimums;
    std::set<std::string> lowered_moves;
    std::set<std::string> lowered_frees;
    std::size_t ordinal = 0;
    for (auto& parameter : fn.parameters) {
      const auto name = parameter.name;
      if (!declared.insert(name).second) throw std::runtime_error("duplicate parameter: " + name);
      parameter.name = "parameter_" + std::to_string(ordinal++);
      const auto minimum = fn.parameter_minimums.find(name);
      if (minimum != fn.parameter_minimums.end())
        lowered_minimums.emplace(parameter.name, minimum->second);
      if (fn.koichiro_moves.count(name)) lowered_moves.insert(parameter.name);
      if (fn.koichiro_frees.count(name)) lowered_frees.insert(parameter.name);
      const bool mutable_owner_method = fn.class_member && !fn.class_getter && owned_class_setter_receiver(parameter.type);
      const bool readonly_receiver = name == "this" && fn.value_method && !fn.class_setter && class_type_name(parameter.type) && !mutable_owner_method;
      parameters.emplace(name, Binding{parameter.type, readonly_receiver ||
          (signatures.at(fn.name).captures.count(name) != 0 && !parameter.no_consume), parameter.name, true});
      bind_alias_parameter(parameter, parameters.at(name));
      parameters.at(name).snapshot_only = signatures.at(fn.name).snapshot_only_captures.count(name) != 0;
    }
    if (lowered_minimums.size() != fn.parameter_minimums.size())
      throw std::runtime_error("@invariant names an unknown parameter: " + fn.name);
    fn.parameter_minimums = std::move(lowered_minimums);
    if (lowered_moves.size() != fn.koichiro_moves.size())
      throw std::runtime_error("@moves names an unknown parameter: " + fn.name);
    fn.koichiro_moves = std::move(lowered_moves);
    if (lowered_frees.size() != fn.koichiro_frees.size())
      throw std::runtime_error("@frees names an unknown parameter: " + fn.name);
    fn.koichiro_frees = std::move(lowered_frees);
    if (!fn.parameter_orders.empty()) {
      std::map<std::string, ParameterOrder> lowered_orders;
      for (const auto& [lower, order] : fn.parameter_orders) {
        if (!parameters.count(lower) || !parameters.count(order.upper))
          throw std::runtime_error("@invariant names an unknown parameter: " + fn.name);
        lowered_orders.emplace(parameters.at(lower).symbol,
                               ParameterOrder{parameters.at(order.upper).symbol, order.strict});
      }
      fn.parameter_orders.swap(lowered_orders);
    }
    if (!fn.reference_effects.empty()) {
      std::map<std::string, std::string> lowered_effects;
      for (const auto& [name, effect] : fn.reference_effects) {
        const auto parameter = parameters.find(name);
        if (parameter == parameters.end())
          throw std::runtime_error("@" + effect + " names an unknown parameter: " + name);
        lowered_effects.emplace(parameter->second.symbol, effect);
      }
      fn.reference_effects.swap(lowered_effects);
    }
    install_captured_callables(parameters, signatures.at(fn.name));
    for (const auto& shadow : signatures.at(fn.name).value_method_shadows)
      parameters.emplace(shadow, Binding{"", false, "", false});
    if (!fn.foreign_cpp.empty()) return;
    // Inferred bodies were checked at their lexical creation site
    // with the same parameter symbols and capture environment.
    ReturnCheck result{fn.result_type};
    const bool terminated = inferred_arrow || check_statements(fn.body, parameters, signatures, result, ordinal, declared);
    if (!terminated && fn.result_type != "void") throw std::runtime_error("function may exit without returning: " + fn.name);
    for (const auto& [name, signature] : signatures) all_signatures.at(name) = signature;
  };
  std::vector<std::size_t> pending;
  for (std::size_t i = 0; i < functions.size(); ++i) {
    auto& fn = functions.at(i);
    if (all_signatures.at(fn.name).result.empty()) pending.push_back(i);
    else check_body(fn);
  }
  // A lifted arrow in a default argument can be visited before the adapter
  // containing its creation site. Recheck readiness after checking adapters.
  while (!pending.empty()) {
    std::vector<std::size_t> waiting;
    for (const auto index : pending) {
      auto& fn = functions.at(index);
      if (all_signatures.at(fn.name).result.empty()) waiting.push_back(index);
      else check_body(fn);
    }
    if (waiting.size() == pending.size())
      throw std::runtime_error("could not infer local arrow result; specify its result type");
    pending = std::move(waiting);
  }
}
}

// @spatial
// @initcheck
