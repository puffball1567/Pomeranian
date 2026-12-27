// @koichiro
#include "dynamic_arrays.hpp"
#include "overload_numeric.hpp"
#include "owned_values.hpp"
#include "owned_arrays.hpp"
#include "dynamic_array_elements.hpp"
#include "dynamic_concat.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "maps.hpp"
#include "function_types.hpp"
#include <stdexcept>

namespace source_frontend {
std::string dynamic_array_element(const std::string& type) {
  return type.rfind("dynamic:", 0) == 0 ? type.substr(8) : "";
}
std::string dynamic_array_result_context(const std::string& result, const std::string& field_name) {
  if (record_type_name(result))
    for (const auto& [name, type] : record_fields(result))
      if (name == field_name && !dynamic_array_element(type).empty()) return type;
  return {};
}
std::string dynamic_array_segment_context(const Expression& segment, const std::string& element) {
  if (element.empty() || segment.kind != "array-new") return {};
  for (const auto& item : segment.arguments)
    if (item.kind == "array-spread") return dynamic_array_type(element);
  return array_type(std::to_string(segment.arguments.size()), element);
}
std::string dynamic_array_type(const std::string& element) {
  const bool generic_element = element.rfind("parameter:", 0) == 0 || element.rfind("parameter-integer:", 0) == 0 || element.rfind("parameter-signed-integer:", 0) == 0 || element.rfind("parameter-unsigned-integer:", 0) == 0 || element.rfind("parameter-comparable:", 0) == 0 || element.rfind("parameter-ordered:", 0) == 0 || element.rfind("parameter-number:", 0) == 0 || element.rfind("parameter-floating:", 0) == 0;
  if (!generic_element && owned_value_element(element).empty() && !dynamic_array_value_element(element))
    throw std::runtime_error("Array requires recursively copyable scalar/string, aggregate, container or function values without capabilities");
  return "dynamic:" + element;
}
void check_dynamic_array(Expression& value, const std::string& expected) {
  if (value.kind.rfind("dynamic-box-", 0) == 0) { check_owned_array_access(value); return; }
  if (value.kind == "dynamic-concat") {
    check_dynamic_concat(value);
    if (!expected.empty() && expected != value.type)
      throw std::runtime_error("dynamic concat result type mismatch");
    return;
  }
  if (value.kind == "dynamic-new") {
    const auto element = dynamic_array_element(expected);
    if (element.empty()) throw std::runtime_error("dynamic array literal requires Array<T> context");
    if (value.arguments.size() > 4096) throw std::runtime_error("dynamic literal exceeds 4096 elements");
    // List-initialized elements: non-narrowing implicit conversions only.
    for (auto& argument : value.arguments)
      if (!convert_list_element(argument, element)) throw std::runtime_error("dynamic array element type mismatch");
    value.type = expected;
  } else {
    const auto arity = value.kind == "dynamic-len" ? 1u : value.kind == "dynamic-read" ? 2u : 3u;
    if (value.kind == "dynamic-append") {
      if (value.arguments.size() < 2 || value.arguments.size() > 65)
        throw std::runtime_error("append requires an Array and 1..64 elements");
    } else if (value.arguments.size() != arity) throw std::runtime_error("dynamic array argument count mismatch");
    const auto type = value.arguments.at(0).type;
    if (!owned_array_payload(type).empty() && value.kind != "dynamic-len" && value.kind != "dynamic-append")
      throw std::runtime_error("Array<Box<T>> uses arrayBoxRead, arrayBoxWrite or arrayBoxReplace for checked access");
    const auto element = dynamic_array_element(type);
    if (element.empty()) throw std::runtime_error("dynamic operation requires Array<T>");
    if (value.kind == "dynamic-len") value.type = "i64";
    else if (value.kind == "dynamic-append") {
      for (std::size_t i = 1; i < value.arguments.size(); ++i)
        if (value.arguments.at(i).type != element) throw std::runtime_error("append element type mismatch");
      value.type = type;
    } else {
      if (!integer_type(value.arguments.at(1).type)) throw std::runtime_error("dynamic index requires an integer");
      if (value.kind == "dynamic-write" && value.arguments.at(2).type != element)
        throw std::runtime_error("arrayWrite element type mismatch");
      value.type = record_type({{"ok", "bool"}, {"value", value.kind == "dynamic-read" ? element : type}});
    }
  }
  value.text.clear();
}
namespace {
bool uses_type(const std::string& type) {
  if (!dynamic_array_element(type).empty()) return true;
  const auto map = map_shape(type);
  if (!map.first.empty()) return uses_type(map.second);
  if (!array_element(type).empty()) return uses_type(array_element(type));
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type)) if (uses_type(field.second)) return true;
  }
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    if (uses_type(shape.result)) return true;
    for (const auto& p : shape.parameters) if (uses_type(p)) return true;
  }
  return false;
}
bool uses_expression(const Expression& e) {
  if (uses_type(e.type)) return true;
  for (const auto& type : e.type_arguments) if (uses_type(type)) return true;
  for (const auto& a : e.arguments) if (uses_expression(a)) return true;
  return false;
}
bool uses_body(const std::vector<Statement>& body) {
  for (const auto& s : body) {
    if (uses_type(s.type) || uses_expression(s.value) || uses_expression(s.index) ||
        uses_body(s.body) || uses_body(s.alternative)) return true;
    for (const auto& index : s.indices) if (uses_expression(index)) return true;
    for (const auto& step : s.path) if (uses_expression(step.index)) return true;
    for (const auto& c : s.cases) if (uses_expression(c.value) || uses_body(c.body)) return true;
  }
  return false;
}
}
bool functions_use_dynamic_arrays(const std::vector<Function>& functions) {
  for (const auto& f : functions) {
    if (uses_type(f.result_type) || uses_body(f.body)) return true;
    for (const auto& p : f.parameters) if (uses_type(p.type) || uses_expression(p.default_value)) return true;
  }
  return false;
}
}

// @spatial
// @initcheck
