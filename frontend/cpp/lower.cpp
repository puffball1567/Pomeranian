// @koichiro
#include "syntax.hpp"
#include "default_invariants.hpp"
#include "strings.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "function_types.hpp"
#include "records.hpp"
#include "value_methods.hpp"
#include "class_operators.hpp"
#include "owned_method_calls.hpp"
#include "function_overloads.hpp"
#include "classes.hpp"
#include "class_inheritance.hpp"
#include "variadics.hpp"
#include "owned_values.hpp"
#include "owned_arrays.hpp"
#include "native_objects.hpp"
#include "native_enums.hpp"
#include "native_unions.hpp"
#include "native_structs.hpp"
#include "bounded_boxes.hpp"
#include "shared_boxes.hpp"
#include "tasks.hpp"
#include "channels.hpp"
#include "source_errors.hpp"
#include "deferred_calls.hpp"
#include "safe_references.hpp"
#include "atomic_operations.hpp"
#include "shared_atomics.hpp"
#include <algorithm>
#include <map>
#include <stdexcept>

namespace source_frontend {
namespace {
// Strings reaching this writer are ASCII identifiers, decimal literals or
// compiler-owned tokens; user string literals are not part of this profile.
std::string quote(const std::string& text) { return json_string(text); }
std::string ir_type(const std::string& type) {
  // Constraint tags are frontend-only. Normalize nested result records too:
  // checked reads/writes may carry a constrained parameter below a field.
  if (type.rfind("record:", 0) == 0) {
    auto fields = record_fields(type);
    for (auto& field : fields) field.second = ir_type(field.second);
    return record_type(std::move(fields));
  }
  if (is_function_type(type)) {
    auto shape = function_shape(type);
    for (auto& parameter : shape.parameters) parameter = ir_type(parameter);
    return function_type(shape.parameters, ir_type(shape.result));
  }
  if (type.rfind("dynamic:", 0) == 0)
    return "dynamic:" + ir_type(type.substr(8));
  const auto map = map_shape(type);
  if (!map.first.empty()) return "map:" + ir_type(map.first) + ":" + ir_type(map.second);
  if (type.rfind("array:", 0) == 0) {
    const auto separator = type.find(':', 6);
    if (separator != std::string::npos)
      return type.substr(0, separator + 1) + ir_type(type.substr(separator + 1));
  }
  for (const auto& source : {std::string("parameter-integer:"), std::string("parameter-signed-integer:"),
                             std::string("parameter-unsigned-integer:"), std::string("parameter-comparable:"), std::string("parameter-ordered:"), std::string("parameter-number:"), std::string("parameter-floating:")})
    if (type.rfind(source, 0) == 0) return "parameter:" + type.substr(source.size());
  return type;
}
// IDs are assigned in emission order and refer to complete, nonrecursive
// definitions. Keep this table local to a single compilation.
struct BodyWriter {
  std::map<std::string, std::size_t> ids;
  std::vector<std::string> records;
  std::vector<std::string> types;
  std::string type_reference(const std::string& type) {
    if (type.size() < 128 || type.size() > 65536) return quote(ir_type(type));
    const bool record = type.starts_with("record:");
    auto& table = record ? records : types;
    const auto [it, inserted] = ids.emplace(type, table.size());
    if (inserted) table.push_back(ir_type(type));
    return quote((record ? "record:#" : "type:#") + std::to_string(it->second));
  }
  std::string expression_json(const Expression&, const std::map<std::string,std::string>&,
                              const std::string& = {});
  std::string statements_json(const std::vector<Statement>&, const std::map<std::string,std::string>&);
};

std::string BodyWriter::expression_json(const Expression& expr, const std::map<std::string,std::string>& symbols,
                            const std::string& statement_operation) {
  if (expr.kind == "discarded-owner-call")
    throw std::runtime_error("discarded owning call requires a discarded statement");
  std::string out = "{\"type\":" + type_reference(expr.type) + ",\"op\":";
  if (!expr.borrowed_array_target.empty()) {
    out += quote("borrowed-" + expr.kind) + ",\"target\":" + quote(symbols.at(expr.borrowed_array_target));
    out += ",\"typeArguments\":[";
    const auto& types = expr.arguments.at(1).type_arguments;
    for (std::size_t i = 0; i < types.size(); ++i) { if (i) out += ","; out += type_reference(types.at(i)); }
    out += "],\"arguments\":[";
    for (std::size_t i = 0; i < expr.arguments.size(); ++i) {
      if (i == 1) continue;
      if (i > 1) out += ",";
      out += expression_json(expr.arguments.at(i), symbols);
    }
    return out + "]}";
  }
  if (expr.kind == "enum-value" || expr.kind == "enum-from-value") return out + quote(expr.kind) + ",\"arguments\":[" + expression_json(expr.arguments.at(0), symbols) + "]}";
  if (expr.kind == "enum-member") return out + quote(expr.kind) + ",\"name\":" + quote(expr.text) + "}";
  if (expr.kind == "string-literal") return out + "\"string-literal\",\"value\":" + quote(expr.text) + "}";
  if (expr.kind == "literal" || expr.kind == "floating-literal" || expr.kind == "typed-constant" || expr.kind == "boolean") return out + "\"constant\",\"value\":" + quote(expr.text) + "}";
  if (expr.kind == "name") return out + "\"variable\",\"name\":" + quote(expr.text) + "}";
  if (expr.kind == "bit-cast" || expr.kind == "static-assert" || expr.kind == "runtime-assert" || expr.kind.rfind("bytes-", 0) == 0) return out + quote(expr.kind) + ",\"arguments\":[" + expression_json(expr.arguments.at(0), symbols) + "]}";
  if (atomic_query(expr.kind))
    return out + quote(expr.kind) + ",\"typeArguments\":[" + type_reference(expr.type_arguments.at(0)) + "]}";
  if (expr.kind == "layout-size" || expr.kind == "layout-align" || expr.kind == "layout-offset") {
    out += quote(expr.kind) + ",\"typeArguments\":[" + type_reference(expr.text) + "]";
    if (expr.kind == "layout-offset") {
      std::string path;
      for (const auto& field : expr.fields) { if (!path.empty()) path += "."; path += field; }
      out += ",\"name\":" + quote(path);
    }
    return out + "}";
  }
  if (expr.kind == "record-field") out += "\"record-field\",\"name\":" + quote(expr.text);
  else if (expr.kind.rfind("native-union-", 0) == 0 || (expr.kind.starts_with("native-struct-") && expr.kind != "native-struct-new")) {
    out += quote(expr.kind);
    if (!expr.text.empty()) out += ",\"name\":" + quote(expr.text);
    if (!statement_operation.empty() && (expr.kind == "native-struct-write" || expr.kind == "native-struct-array-write"))
      out += ",\"operator\":" + quote(statement_operation);
  }
  else if (expr.kind.rfind("tuple-", 0) == 0) out += quote(expr.kind);
  else if (expr.kind == "record-merge") out += "\"record-merge\"";
  else if (expr.kind == "record-new" || expr.kind == "native-struct-new") {
    out += quote(expr.kind) + ",\"fields\":[";
    for (std::size_t i = 0; i < expr.fields.size(); ++i) { if (i != 0) out += ","; out += quote(expr.fields.at(i)); }
    out += "]";
  }
  else if (expr.kind == "call" || expr.kind == "function-ref") {
    out += quote(expr.kind) + ",\"target\":" + quote(symbols.at(expr.text));
    if (expr.snapshot_arguments) out += ",\"snapshotArguments\":true";
    if (!expr.type_arguments.empty()) {
      out += ",\"typeArguments\":[";
      for (std::size_t i = 0; i < expr.type_arguments.size(); ++i) { if (i) out += ","; out += type_reference(expr.type_arguments.at(i)); }
      out += "]";
    }
  }
  else if (expr.kind.rfind("enum-",0)==0) out += quote(expr.kind);
  else if (expr.kind.rfind("channel-",0)==0 || expr.kind.rfind("task-", 0) == 0 || expr.kind.rfind("shared-", 0) == 0 || expr.kind.rfind("weak-", 0) == 0) out += quote(expr.kind);
  else if (expr.kind.rfind("complex-", 0) == 0) out += quote(expr.kind);
  else if (expr.kind.rfind("ref-", 0) == 0) out += quote(expr.kind);
  else if (expr.kind.rfind("bounded-", 0) == 0) out += quote(expr.kind);
  else if (expr.kind.rfind("console-", 0) == 0) out += quote(expr.kind);
  else if (expr.kind == "mmio-read" || expr.kind == "mmio-write") out += quote(expr.kind);
  else if (expr.kind.rfind("union-", 0) == 0) out += quote(expr.kind);
  else if (expr.kind == "atomic-new" || expr.kind == "atomic-nil" || expr.kind == "atomic-has" ||
           expr.kind == "atomic-notify-one" || expr.kind == "atomic-notify-all" ||
           expr.kind == "atomic-is-lock-free") out += quote(expr.kind);
  else if (expr.kind.starts_with("atomic-compare-exchange")) {
    out += quote(expr.kind) + ",\"operator\":" + quote(expr.text) + ",\"value\":" + quote(expr.fields.at(0));
  }
  else if (expr.kind == "integer-compare") out += quote(expr.kind) + ",\"operator\":" + quote(expr.text);
  else if (expr.kind == "integer-in-range")
    out += quote(expr.kind) + ",\"typeArguments\":[" + type_reference(expr.type_arguments.at(0)) + "]";
  else if (expr.kind == "convert") out += "\"convert\",\"target\":" + quote(ir_type(expr.text));
  else if (expr.kind == "owned-new" || expr.kind == "owned-read" || expr.kind == "owned-write" || expr.kind == "select" || expr.kind == "indirect-call" || expr.kind == "optional-call" || expr.kind == "function-nil" || expr.kind == "function-isnil" || expr.kind == "function-coalesce" || expr.kind.rfind("sequence-", 0) == 0 || expr.kind.rfind("string-", 0) == 0 || expr.kind.rfind("array-", 0) == 0 || expr.kind.rfind("dynamic-", 0) == 0 || expr.kind.rfind("map-", 0) == 0 || expr.kind.rfind("integer-", 0) == 0 || expr.kind.rfind("checked-", 0) == 0 || expr.kind.rfind("saturating-", 0) == 0) out += quote(expr.kind);
  else out += quote(expr.kind) + ",\"operator\":" + quote(expr.text);
  out += ",\"arguments\":[";
  bool first = true;
  for (const auto& argument : expr.arguments) {
    if (!first) out += ",";
    first = false;
    out += expression_json(argument, symbols);
  }
  return out + "]}";
}
std::string BodyWriter::statements_json(const std::vector<Statement>& body, const std::map<std::string,std::string>& symbols) {
  std::string out = "[";
  bool first = true;
  for (const auto& s : body) {
    if (!first) out += ",";
    first = false;
    if (s.kind == "try") out += "{\"op\":\"try\",\"name\":" + quote(s.name) + ",\"type\":\"i64\",\"body\":" + statements_json(s.body, symbols) + ",\"else\":" + statements_json(s.alternative, symbols) + "}";
    else if (s.kind == "block") out += "{\"op\":\"block\",\"body\":" + statements_json(s.body, symbols) + "}";
    else if (s.kind == "trap" || s.kind == "break" || s.kind == "continue" || (s.kind == "return" && s.value.kind.empty())) out += "{\"op\":" + quote(s.kind) +
      (s.koichiro_goto_noreturn ? ",\"koichiroGotoNoreturn\":true}" : "}");
    else if (s.kind == "switch") {
      out += "{\"op\":\"switch\",\"value\":" + expression_json(s.value, symbols) + ",\"cases\":[";
      bool first_case = true;
      for (const auto& c : s.cases) {
        if (!first_case) out += ",";
        first_case = false;
        out += c.is_default ? "{\"default\":true" : "{\"values\":[" + expression_json(c.value, symbols) + "]";
        out += ",\"fallthrough\":" + std::string(c.fallthrough ? "true" : "false") + ",\"body\":" + statements_json(c.body, symbols) + "}";
      }
      out += "]}";
    }
    else if (s.is_loop()) out += "{\"op\":" + quote(s.kind) + ",\"condition\":" + expression_json(s.value, symbols) +
      (s.kind == "for" ? ",\"post\":" + statements_json(s.alternative, symbols) : "") +
      (s.koichiro_goto_backward ? ",\"koichiroGotoBackward\":true" : "") +
      ",\"body\":" + statements_json(s.body, symbols) + "}";
    else if (s.kind == "if") out += "{\"op\":\"if\",\"condition\":" + expression_json(s.value, symbols) +
      ",\"then\":" + statements_json(s.body, symbols) + ",\"else\":" + statements_json(s.alternative, symbols) + "}";
    else if (s.kind == "discard" && s.value.kind == "discarded-owner-call") {
      if (s.value.arguments.size() != 1 || s.value.arguments.front().kind != "call")
        throw std::runtime_error("invalid discarded owning call during lowering");
      out += "{\"op\":\"discard\",\"value\":" + expression_json(s.value.arguments.front(), symbols) + "}";
    }
    else {
      const auto op = (s.kind == "let" || s.kind == "const") ? "declare" : s.kind;
      if (op == "destructor") out += "{\"op\":\"defer\",\"destructor\":true";
      else out += "{\"op\":" + quote(op);
      if (!s.value.kind.empty()) out += ",\"value\":" + expression_json(s.value, symbols, s.operation);
      if (!s.name.empty()) out += ",\"name\":" + quote(s.name);
      if (!s.type.empty()) out += ",\"type\":" + type_reference(s.type);
      if (!s.cpp_alias.empty()) {
        out += ",\"cppAlias\":" + quote(s.cpp_alias);
        if (s.cpp_alias.ends_with("pointer") ? s.const_pointee : s.kind == "const")
          out += ",\"readOnly\":true";
      } else if (s.kind == "const" && (s.type.starts_with("array:") || s.type.starts_with("dynamic:") || native_struct_type(s.type) || native_union_type(s.type) || !shared_atomic_element(s.type).empty() || !task_element(s.type).empty() || shared_reference_type(s.type) || !bounded_box_element(s.type).empty() || native_object_type(s.type) || !owned_value_element(s.type).empty() || !owned_array_payload(s.type).empty() || owned_record_type(s.type) || !reference_element(s.type).empty()))
        out += ",\"readOnly\":true";
      if (s.kind == "array-set" || s.kind == "array-update") {
        if (s.indices.empty()) out += ",\"index\":" + expression_json(s.index, symbols);
        else {
          out += ",\"indices\":[" + expression_json(s.index, symbols);
          for (const auto& index : s.indices) out += "," + expression_json(index, symbols);
          out += "]";
        }
      }
      if (!s.path.empty()) {
        out += ",\"path\":[";
        bool first_step = true;
        for (const auto& step : s.path) {
          if (!first_step) out += ",";
          first_step = false;
          out += step.field.empty() ? "{\"index\":" + expression_json(step.index, symbols) + "}" : "{\"field\":" + quote(step.field) + "}";
        }
        out += "]";
      }
      if (s.kind == "array-update" || s.kind == "value-update") out += ",\"operator\":" + quote(s.operation);
      if (s.maintains_invariant) out += ",\"maintainsInvariant\":true";
      if (s.koichiro_copy) out += ",\"koichiroCopy\":true";
      if (s.koichiro_mem) out += ",\"koichiroMem\":true";
      if (s.koichiro_allocator) out += ",\"koichiroAllocator\":true";
      if (s.koichiro_move) out += ",\"koichiroMove\":true";
      if (s.koichiro_adopts) out += ",\"koichiroAdopts\":true";
      if (s.koichiro_goto_finally) out += ",\"koichiroGotoFinally\":true";
      if (s.koichiro_goto_noreturn) out += ",\"koichiroGotoNoreturn\":true";
      if (s.koichiro_variant) out += ",\"koichiroVariant\":true";
      if (s.koichiro_escapes) out += ",\"koichiroEscapes\":true";
      if (s.koichiro_arena) out += ",\"koichiroArena\":true";
      if (s.koichiro_arena_alloc) out += ",\"koichiroArenaAlloc\":true";
      if (!s.koichiro_call_targets.empty()) {
        out += ",\"koichiroCalls\":[";
        for (std::size_t i = 0; i < s.koichiro_call_targets.size(); ++i) {
          if (i != 0) out += ",";
          out += quote(symbols.at(s.koichiro_call_targets[i].text));
        }
        out += "]";
      }
      out += "}";
    }
    if (s.source_location.line != 0) {
      out.pop_back();
      out += ",\"sourceLine\":" + std::to_string(s.source_location.line) +
             ",\"sourceColumn\":" + std::to_string(s.source_location.column) + "}";
    }
  }
  return out + "]";
}
void prepare_functions(std::vector<Function>& functions, const std::string& entry, bool require_exports) {
  check_rest_declarations(functions, entry);
  prepare_class_operators(functions);
  prepare_value_methods(functions);
  prepare_function_overloads(functions, entry);
  lower_labeled_loops(functions);
  lower_default_parameters(functions);
  check(functions, entry, require_exports);
  check_constructor_delegation(functions);
  lower_class_views(functions);
  forward_invariant_defaults(functions);
  infer_source_errors(functions, entry);
  check_deferred_calls(functions);
  lower_class_destructors(functions);
  chain_class_destructors(functions);
  // Nominal source checks finish before structural KIR storage is selected.
  erase_class_types(functions);
}
}

void check_buffer(std::vector<Function>& functions) {
  prepare_functions(functions, "", false);
}

std::string lower(std::vector<Function> functions, const std::string& entry, unsigned pointer_bits, const std::string& data_model) {
  if (pointer_bits != 0 && pointer_bits != 32 && pointer_bits != 64) throw std::runtime_error("pointer width must be 32 or 64");
  prepare_functions(functions, entry, true);
  // Module constants are checked and substituted into uses; they create no
  // runtime global storage or synthetic callable in KIR.
  functions.erase(std::remove_if(functions.begin(), functions.end(),
      [](const Function& fn) { return fn.global_constant; }), functions.end());
  BodyWriter writer;
  const auto receiver_types = owned_receiver_types(functions);
  std::map<std::string,std::string> symbols;
  std::size_t ordinal = 0;
  for (const auto& fn : functions) symbols.emplace(fn.name, "source_fn_" + std::to_string(ordinal++));
  std::string out = "{\"version\":2,\"name\":\"source\",\"entry\":" + quote(entry.empty() ? "" : symbols.at(entry));
  bool foreign = false;
  for (const auto& fn : functions) foreign = foreign || !fn.foreign_cpp.empty();
  if (foreign || functions_use_native_enums(functions) || functions_use_source_errors(functions) || functions_use_strings(functions) || functions_use_dynamic_arrays(functions) || functions_use_maps(functions) || functions_use_owned_values(functions) || functions_use_shared_boxes(functions) || functions_use_tasks(functions) || functions_use_synchronized_storage(functions)) out += ",\"memory\":\"hosted\"";
  if (pointer_bits != 0) out += ",\"pointerBits\":" + std::to_string(pointer_bits);
  if (!data_model.empty()) {
    if (data_model != "ilp32" && data_model != "lp64" && data_model != "llp64") throw std::runtime_error("unsupported C++ data model");
    out += ",\"dataModel\":\"" + data_model + "\"";
  }
  if (entry.empty()) {
    out += ",\"library\":true,\"exports\":[";
    bool first_export = true;
    for (const auto& fn : functions) if (fn.public_export) {
      if (!first_export) out += ",";
      first_export = false;
      out += "{\"name\":" + quote(fn.name) + ",\"symbol\":" + quote(symbols.at(fn.name)) + "}";
    }
    out += "]";
  }
  out += ",\"functions\":[";
  bool first = true;
  for (const auto& fn : functions) {
    if (!first) out += ",";
    first = false;
    out += "{\"name\":" + quote(fn.name) + ",\"symbol\":" + quote(symbols.at(fn.name)) + ",\"result\":" + writer.type_reference(fn.result_type);
    if (!fn.source_file.empty()) {
      out += ",\"sourceFile\":" + quote(fn.source_file);
      if (!fn.source_name.empty()) out += ",\"sourceName\":" + quote(fn.source_name);
      if (fn.source_location.line != 0) {
        out += ",\"sourceLine\":" + std::to_string(fn.source_location.line) +
               ",\"sourceColumn\":" + std::to_string(fn.source_location.column);
      }
    }
    out += ",\"parameters\":[";
    bool first_parameter = true;
    for (const auto& parameter : fn.parameters) {
      const bool owned_receiver = first_parameter && receiver_types.count(fn.name) != 0;
      if (!first_parameter) out += ",";
      first_parameter = false;
      out += "{\"name\":" + quote(parameter.name) + ",\"type\":" + writer.type_reference(parameter.type);
      if (!parameter.cpp_alias.empty()) out += ",\"cppAlias\":" + quote(parameter.cpp_alias);
      if (parameter.no_consume) out += ",\"noConsume\":true";
      else if (owned_receiver) {
        if (fn.class_setter || fn.class_getter)
          out += ",\"ownership\":" + quote(fn.class_setter ? "borrow-mut" : "borrow");
        else out += ",\"noConsume\":true";
      }
      out += "}";
    }
    out += "]";
    if (fn.throws_source_error) out += ",\"throws\":true";
    if (fn.must_use_result) out += ",\"mustUseResult\":true";
    if (fn.no_source_throw) out += ",\"noSourceThrow\":true";
    if (!fn.parameter_minimums.empty()) {
      out += ",\"parameterMinimums\":{";
      bool first_minimum = true;
      for (const auto& [name, minimum] : fn.parameter_minimums) {
        if (!first_minimum) out += ",";
        first_minimum = false;
        out += quote(name) + ":" + quote(minimum);
      }
      out += "}";
    }
    if (!fn.parameter_orders.empty()) {
      out += ",\"parameterOrders\":{";
      bool first_order = true;
      for (const auto& [lower, order] : fn.parameter_orders) {
        if (!first_order) out += ",";
        first_order = false;
        out += quote(lower) + ":{\"upper\":" + quote(order.upper);
        if (order.strict) out += ",\"strict\":true";
        out += "}";
      }
      out += "}";
    }
    if (fn.require_koichiro) out += fn.foreign_cpp.empty() ? ",\"sourceKoichiro\":true" : ",\"requireKoichiro\":true";
    if (!fn.koichiro_review.empty()) out += ",\"koichiroReview\":" + quote(fn.koichiro_review);
    if (fn.koichiro_box_raii) out += ",\"koichiroBoxRAII\":true";
    if (fn.koichiro_owns_result) out += ",\"koichiroOwnsResult\":true";
    if (!fn.koichiro_frees.empty()) {
      out += ",\"koichiroFrees\":[";
      bool first_free = true;
      for (const auto& name : fn.koichiro_frees) {
        if (!first_free) out += ",";
        first_free = false;
        out += quote(name);
      }
      out += "]";
    }
    if (fn.koichiro_ownership_overlay) out += ",\"koichiroOwnershipOverlay\":true";
    const auto& package = fn.koichiro_contract_package;
    if (!package.name.empty()) {
      out += ",\"koichiroContractPackage\":{\"name\":" + quote(package.name) + ",\"version\":" + quote(package.version) + ",\"requires\":[";
      bool first_requirement = true;
      for (const auto& [name, value] : package.requires_definitions) {
        if (!first_requirement) out += ",";
        first_requirement = false;
        out += "{\"name\":" + quote(name) + ",\"value\":" + quote(value) + "}";
      }
      out += "]}";
    }
    if (!fn.koichiro_moves.empty()) {
      out += ",\"koichiroMoves\":[";
      bool first_move = true;
      for (const auto& name : fn.koichiro_moves) {
        if (!first_move) out += ",";
        first_move = false;
        out += quote(name);
      }
      out += "]";
    }
    if (!fn.cpp_annotations.counted_by.first.empty()) {
      out += ",\"cppCountedBy\":{\"pointer\":" + quote(fn.cpp_annotations.counted_by.first) +
          ",\"count\":" + quote(fn.cpp_annotations.counted_by.second) + "}";
    }
    if (!fn.cpp_annotations.unique.empty()) out += ",\"cppUnique\":" + quote(fn.cpp_annotations.unique);
    if (!fn.cpp_annotations.list.first.empty()) {
      out += ",\"cppList\":{\"nodeType\":" + quote(fn.cpp_annotations.list.first) +
          ",\"link\":" + quote(fn.cpp_annotations.list.second) +
          ",\"head\":" + quote(fn.cpp_annotations.drains) + "}";
    }
    if (fn.cpp_annotations.has_locks()) {
      const auto& annotations = fn.cpp_annotations;
      out += ",\"cppLocks\":{\"classes\":[";
      bool first = true;
      for (const auto& [mutex, name] : annotations.lock_classes) {
        if (!first) out += ",";
        first = false;
        out += "{\"mutex\":" + quote(mutex) + ",\"name\":" + quote(name) + "}";
      }
      out += "]";
      if (!annotations.lock_order.first.empty()) {
        out += ",\"order\":{\"first\":" + quote(annotations.lock_order.first) +
            ",\"second\":" + quote(annotations.lock_order.second) + "}";
      }
      if (!annotations.guarded_field.empty()) {
        out += ",\"guarded\":{\"record\":" + quote(annotations.guarded_field[0]) +
            ",\"field\":" + quote(annotations.guarded_field[1]) +
            ",\"mutex\":" + quote(annotations.guarded_field[2]) + "}";
      }
      if (!annotations.lock_handoff.empty()) {
        out += ",\"handoff\":{";
        bool first_effect = true;
        for (const auto& [effect, helper] : annotations.lock_handoff) {
          if (!first_effect) out += ",";
          first_effect = false;
          out += quote(effect) + ":{\"helper\":" + quote(helper.first) + ",\"lock\":" + quote(helper.second) + "}";
        }
        out += "}";
      }
      out += "}";
    }
    if (fn.cpp_annotations.has_jump()) {
      out += ",\"cppJump\":{\"helper\":" + quote(fn.cpp_annotations.jumping_helper) +
          ",\"target\":" + quote(fn.cpp_annotations.jump_target.second) + "}";
    }
    if (!fn.cpp_annotations.realloc.first.empty()) {
      out += ",\"cppRealloc\":{\"owner\":" + quote(fn.cpp_annotations.realloc.first) +
          ",\"result\":" + quote(fn.cpp_annotations.realloc.second) + "}";
    }
    if (!fn.cpp_annotations.distinct.empty()) {
      const auto& distinct = fn.cpp_annotations.distinct;
      out += ",\"cppDistinct\":{\"helper\":" + quote(distinct[0]) +
          ",\"first\":" + quote(distinct[1]) + ",\"second\":" + quote(distinct[2]) + "}";
    }
    if (!fn.cpp_annotations.unsafe_release.empty())
      out += ",\"cppUnsafeRelease\":" + quote(fn.cpp_annotations.unsafe_release);
    const auto& refcount = fn.cpp_annotations.refcounted;
    if (!refcount.type.empty()) {
      out += ",\"cppRefcounted\":{\"type\":" + quote(refcount.type) +
          ",\"count\":" + quote(refcount.count) + ",\"retain\":" + quote(refcount.retain) +
          ",\"release\":" + quote(refcount.release) + ",\"destroy\":" + quote(refcount.destroy) + "}";
    }
    if (!fn.cpp_annotations.returns_into.empty()) out += ",\"cppReturnsInto\":" + quote(fn.cpp_annotations.returns_into);
    if (!fn.cpp_annotations.nonnull.empty()) out += ",\"cppNonnull\":" + quote(fn.cpp_annotations.nonnull);
    if (fn.cpp_annotations.nullable) out += ",\"cppNullable\":true";
    if (!fn.reference_effects.empty()) {
      out += ",\"referenceEffects\":{";
      bool first_effect = true;
      for (const auto& [name, effect] : fn.reference_effects) {
        if (!first_effect) out += ",";
        first_effect = false;
        out += quote(name) + ":" + quote(effect);
      }
      out += "}";
    }
    if (!fn.koichiro_checks.empty()) {
      out += ",\"koichiroChecks\":[";
      bool first_check = true;
      for (const auto& check : fn.koichiro_checks) {
        if (!first_check) out += ",";
        first_check = false;
        out += quote(check);
      }
      out += "]";
    }
    if (!fn.type_parameters.empty()) {
      out += ",\"typeParameters\":[";
      for (std::size_t i = 0; i < fn.type_parameters.size(); ++i) {
        if (i) out += ",";
        const auto constraint = i < fn.type_parameter_constraints.size() ? fn.type_parameter_constraints.at(i) : "any";
        out += "{\"name\":" + quote(fn.type_parameters.at(i)) + ",\"constraint\":" + quote(constraint) + "}";
      }
      out += "]";
    }
    out += ",\"exportC\":" + std::string(fn.name == entry || fn.c_export ? "true" : "false");
    if (fn.c_export) out += ",\"exportSymbol\":" + quote(fn.name);
    if (!fn.foreign_cpp.empty()) out += ",\"foreignCPP\":" + fn.foreign_cpp;
    out += ",\"body\":" + writer.statements_json(fn.body, symbols) + "}";
  }
  out += "]";
  if (!writer.records.empty()) {
    out += ",\"recordTypes\":[";
    for (std::size_t i = 0; i < writer.records.size(); ++i) {
      if (i) out += ",";
      out += quote(writer.records.at(i));
    }
    out += "]";
  }
  if (!writer.types.empty()) {
    out += ",\"types\":[";
    for (std::size_t i = 0; i < writer.types.size(); ++i) {
      if (i) out += ",";
      out += quote(writer.types.at(i));
    }
    out += "]";
  }
  return out + "}\n";
}
}

// @spatial
// @initcheck
