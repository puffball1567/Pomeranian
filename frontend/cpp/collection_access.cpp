// @koichiro
#include "collection_access.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "generic_copy_values.hpp"
#include "maps.hpp"
#include "native_structs.hpp"
#include "owned_arrays.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool builtin_int64_argument(const Expression& call, std::size_t index) {
  if (index == 0) return false;
  const auto& op = call.kind;
  if (op == "string-find" || op == "string-find-last" || op == "string-includes" ||
      op == "string-prefix" || op == "string-suffix" || op == "string-split-n" ||
      op == "dynamic-box-index-of" || op == "dynamic-box-last-index-of" ||
      op == "dynamic-box-includes")
    return index == 2;
  if (op == "string-repeat-bytes" || op == "string-pad-start-bytes" ||
      op == "string-pad-end-bytes")
    return index == 1 || index + 1 == call.arguments.size();
  if (op == "dynamic-box-clone-range" || op == "dynamic-box-extract-range" ||
      op == "dynamic-box-erase-range" || op == "dynamic-box-rotate-at" ||
      op == "dynamic-box-copy-within")
    return true;
  if (op == "dynamic-box-fill") return index >= 2;
  if (op == "dynamic-box-splice") return index <= 2;
  return (op == "array-slice" || op == "array-splice") && index <= 2 &&
      !dynamic_array_element(call.arguments.at(0).type).empty();
}

bool lower_collection_property(Expression& value) {
  if (value.kind != "record-field" || value.arguments.size() != 1) return false;
  const auto& type = value.arguments.front().type;
  std::string operation;
  if (value.text == "length") {
    if (positional_tuple_type(type)) operation = "tuple-length";
    else if (type == "string") operation = "string-len";
    else if (!array_element(type).empty()) operation = "array-len";
    else if (!dynamic_array_element(type).empty()) operation = "dynamic-len";
  } else if (value.text == "size" && !map_shape(type).first.empty()) operation = "map-len";
  if (operation.empty()) return false;
  if (!value.type_arguments.empty()) throw std::runtime_error("collection properties do not accept type arguments");
  if (operation == "array-len" && lower_native_struct_array_length(value)) return true;
  value.kind = std::move(operation);
  value.type = "i64";
  value.text.clear();
  return true;
}

bool sequence_fallback_access(const std::string& kind) {
  return kind == "sequence-at-or" || kind == "sequence-read-or";
}

bool sequence_write_operation(const std::string& kind) {
  return kind == "sequence-with" || kind == "sequence-write";
}

std::string sequence_access_element(const std::string& source) {
  if (source == "string") return "u8";
  const auto fixed = array_element(source);
  return fixed.empty() ? dynamic_array_element(source) : fixed;
}

void check_sequence_access(Expression& value) {
  const bool fallback = sequence_fallback_access(value.kind);
  const bool write = sequence_write_operation(value.kind);
  if ((!fallback && !write && value.kind != "sequence-at" && value.kind != "sequence-read") ||
      value.arguments.size() != (fallback || write ? 3u : 2u) || !value.type_arguments.empty())
    throw std::runtime_error(write ? "sequence write requires an index and replacement" :
        fallback ? "sequence fallback access requires an index and fallback" :
        "checked sequence access requires a receiver and integer index without type arguments");
  const auto& source = value.arguments.front().type;
  const auto payload = fallback ? owned_array_payload(source) : std::string{};
  const auto element = payload.empty() ? sequence_access_element(source) : payload;
  const bool byte_only = value.kind == "sequence-read" || value.kind == "sequence-write";
  if (element.empty() || !generic_copy_value_type(element) || (byte_only && source != "string"))
    throw std::runtime_error("checked sequence access requires a string or copyable fixed/owning array");
  if (!integer_type(value.arguments.at(1).type)) throw std::runtime_error("sequence index must be a fixed-width integer");
  if (fallback && value.arguments.at(2).type != element)
    throw std::runtime_error("sequence fallback must match the element type");
  if (write && value.arguments.at(2).type != element)
    throw std::runtime_error("sequence replacement must match the element type");
  value.type = fallback ? element : record_type({{"ok", "bool"}, {"value", write ? source : element}});
  value.text.clear();
}
}

// @spatial
// @initcheck
