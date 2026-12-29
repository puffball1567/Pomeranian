// @koichiro
#include "arrays.hpp"
#include "overload_numeric.hpp"
#include "tuple_spread.hpp"
#include "native_enums.hpp"
#include "native_structs.hpp"
#include "dynamic_arrays.hpp"
#include "dynamic_concat.hpp"
#include "maps.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include "operators.hpp"
#include "function_types.hpp"
#include "records.hpp"
#include "owned_values.hpp"
#include "owned_arrays.hpp"
#include <charconv>
#include <stdexcept>

namespace source_frontend {
std::string array_type(const std::string& length, const std::string& element) {
  unsigned size = 0;
  const auto parsed = std::from_chars(length.data(), length.data() + length.size(), size);
  if (parsed.ec != std::errc{} || parsed.ptr != length.data() + length.size() || size > 4096)
    throw std::runtime_error("array length must be 0..4096");
  unsigned rank = 1, budget = size == 0 ? 1 : size;
  auto leaf = element;
  while (leaf.rfind("array:", 0) == 0) {
    if (++rank > 8) throw std::runtime_error("array rank exceeds 8");
    const auto extent = std::stoul(leaf.substr(6, leaf.find(':', 6) - 6));
    if (extent > 4096 || (extent != 0 && budget > 4096 / extent))
      throw std::runtime_error("array shape exceeds 4096 storage units");
    budget *= extent == 0 ? 1 : extent;
    leaf = array_element(leaf);
  }
  const bool generic_leaf = leaf.rfind("parameter:", 0) == 0 || leaf.rfind("parameter-integer:", 0) == 0 || leaf.rfind("parameter-signed-integer:", 0) == 0 || leaf.rfind("parameter-unsigned-integer:", 0) == 0 || leaf.rfind("parameter-comparable:", 0) == 0 || leaf.rfind("parameter-ordered:", 0) == 0 || leaf.rfind("parameter-number:", 0) == 0 || leaf.rfind("parameter-floating:", 0) == 0;
  if (!owned_array_payload(leaf).empty()) throw std::runtime_error("fixed arrays of move-only dynamic arrays require a move-storage contract");
  if (owned_record_type(leaf)) throw std::runtime_error("arrays of owning records are not supported yet");
  if (!generic_leaf && !native_enum_type(leaf) && !native_struct_type(leaf) && !numeric_type(leaf) && !complex_type(leaf) && leaf != "bool" && leaf != "string" && !is_function_type(leaf) && !record_type_name(leaf) && dynamic_array_element(leaf).empty() && map_shape(leaf).first.empty()) throw std::runtime_error("array requires concrete or generic value leaf elements");
  if (native_struct_type(leaf) && native_struct_storage_units(leaf) > 4096 / budget)
    throw std::runtime_error("native array shape exceeds 4096 storage units");
  const auto type = "array:" + std::to_string(size) + ":" + element;
  value_storage_units(type); return type;
}
std::string array_element(const std::string& type) {
  if (type.rfind("array:", 0) != 0) return "";
  return type.substr(type.find(':', 6) + 1);
}
void check_array_literal(Expression& value, const std::string& expected) {
  std::string element = array_element(expected);
  if (element.empty()) {
    if (value.arguments.empty()) throw std::runtime_error("empty array requires an explicit type");
    element = value.arguments.front().type;
  }
  value.type = array_type(std::to_string(value.arguments.size()), element);
  if (!expected.empty() && value.type != expected) throw std::runtime_error("array literal shape mismatch");
  // Elements of a typed array literal are list-initialized: implicit
  // conversions apply unless they narrow ([dcl.init.list]/7).
  const bool typed = !expected.empty();
  for (auto& argument : value.arguments)
    if (typed ? !convert_list_element(argument, element) : argument.type != element)
      throw std::runtime_error("array element type mismatch");
}
void check_array_concat(Expression& value, const std::string& flat_map_element) {
  if (value.arguments.size() < 2 || value.arguments.size() > 64) throw std::runtime_error("concat requires 2..64 fixed arrays");
  const auto element = array_element(value.arguments.front().type);
  if (element.empty()) throw std::runtime_error("concat requires fixed arrays");
  unsigned long total = 0;
  for (const auto& argument : value.arguments) {
    if (array_element(argument.type) != element) throw std::runtime_error("concat element type mismatch");
    total += std::stoul(argument.type.substr(6, argument.type.find(':', 6) - 6));
  }
  if (element == flat_map_element && total > 4096 / value_storage_units(element)) {
    value.kind = "dynamic-concat";
    check_dynamic_concat(value);
    return;
  }
  if (total > 4096) throw std::runtime_error("concat exceeds 4096 elements");
  value.type = array_type(std::to_string(total), element);
  value.text.clear();
}
void check_array_pattern(Expression& value) {
  const auto source = value.arguments.at(0);
  if (positional_tuple_type(source.type)) {
    if (std::stoul(value.text) > record_fields(source.type).size()) throw std::runtime_error("tuple destructuring pattern exceeds tuple length");
    value = source; return;
  }
  if (array_element(source.type).empty()) throw std::runtime_error("destructuring requires a fixed array");
  const auto length = std::stoul(source.type.substr(6, source.type.find(':', 6) - 6));
  if (std::stoul(value.text) > length) throw std::runtime_error("destructuring pattern exceeds array length");
  value = source;
}
void lower_array_rest(Expression& value) {
  if (lower_tuple_rest(value)) return;
  const auto source = value.arguments.at(0);
  const auto element = array_element(source.type);
  if (element.empty()) throw std::runtime_error("array rest requires a fixed array");
  const auto length = std::stoul(source.type.substr(6, source.type.find(':', 6) - 6));
  const auto start = std::stoul(value.text);
  if (start > length) throw std::runtime_error("rest offset exceeds array length");
  // The source is a hidden immutable snapshot, so repeated field reads cannot
  // re-evaluate the original expression or observe partially assigned targets.
  if (source.kind != "name") throw std::runtime_error("array rest requires a snapshot");
  Expression result{"array-new", "", {}};
  result.type = array_type(std::to_string(length - start), element);
  for (auto i = start; i < length; ++i) {
    Expression item{"array-index", "", {source, Expression{"literal", std::to_string(i), {}}}};
    item.type = element; result.arguments.push_back(item);
  }
  value = result;
}
void check_array_index(const std::string& type, const Expression& index) {
  if (array_element(type).empty()) throw std::runtime_error("index requires an array");
  if (!integer_type(index.type)) throw std::runtime_error("array index requires an integer");
  if (index.kind == "literal") {
    unsigned position = 0;
    const auto parsed = std::from_chars(index.text.data(), index.text.data()+index.text.size(), position);
    const auto length = std::stoul(type.substr(6, type.find(':',6)-6));
    if (parsed.ec != std::errc{} || parsed.ptr != index.text.data()+index.text.size() || position >= length)
      throw std::runtime_error("constant array index out of bounds");
  }
}
void check_array_update(const Statement& statement) {
  auto element = array_element(statement.type);
  for (const auto& index : statement.indices) {
    (void)index;
    element = array_element(element);
  }
  if (element == "string" && statement.operation == "+" && statement.value.type == "string") return;
  if ((floating_type(element) || numeric_parameter_type(element)) && floating_arithmetic(statement.operation) && statement.value.type == element) return;
  if (complex_type(element) && floating_arithmetic(statement.operation) && statement.value.type == element) return;
  if (!integer_type(element) || !integer_binary(statement.operation))
    throw std::runtime_error("array compound update requires integer operands and an arithmetic operator");
  if (statement.operation == "<<" || statement.operation == ">>") {
    if (!integer_type(statement.value.type)) throw std::runtime_error("shift count requires an integer");
    if (statement.value.kind == "literal" && statement.value.text.front() == '-' && statement.value.text != "-0")
      throw std::runtime_error("negative constant shift count");
  } else if (statement.value.type != element &&
      (!integer_type(statement.value.type) || integer_parameter_type(element) || integer_parameter_type(statement.value.type)))
    throw std::runtime_error("array update type mismatch");
}
}

// @spatial
// @initcheck
