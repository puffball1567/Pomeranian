// @koichiro
#include "records.hpp"
#include "overload_numeric.hpp"
#include "record_encoding.hpp"
#include "tuple_types.hpp"
#include "native_enums.hpp"
#include "strings.hpp"
#include "function_types.hpp"
#include "arrays.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include "classes.hpp"
#include "owned_values.hpp"
#include "native_objects.hpp"
#include "bounded_boxes.hpp"
#include "shared_boxes.hpp"
#include "tasks.hpp"
#include "channels.hpp"
#include "shared_atomics.hpp"
#include "safe_references.hpp"
#include <algorithm>
#include <set>
#include <stdexcept>

namespace source_frontend {
bool record_type_name(const std::string& type) { return type.rfind("record:", 0) == 0 || class_type_name(type); }
bool positional_tuple_type(const std::string& type) {
  if (!record_type_name(type) || class_type_name(type)) return false;
  const auto fields = record_fields(type);
  for (std::size_t i = 0; i < fields.size(); ++i) {
    const auto expected = tuple_field_name(i);
    if (fields.at(i).first != expected) return false;
  }
  return true;
}
std::string positional_tuple_field(const std::string& type, std::size_t index) {
  if (!positional_tuple_type(type) || index >= record_fields(type).size())
    throw std::runtime_error("tuple position is out of range");
  return tuple_field_name(index);
}
std::string record_source_field(const std::string& token) {
  if (!token.empty() && (token.front() == '"' || token.front() == '\''))
    return record_literal_key(Expression{"string-literal", string_literal_hex(token), {}});
  if (!record_field_name(token)) throw std::runtime_error("invalid record field name");
  return token;
}
std::string member_literal_key(const Expression& expression) {
  if (expression.kind != "string-literal") throw std::runtime_error("record key requires a string literal");
  std::string name;
  for (std::size_t i = 0; i < expression.text.size(); i += 2)
    name += static_cast<char>(std::stoul(expression.text.substr(i, 2), nullptr, 16));
  if (!member_selector_name(name)) throw std::runtime_error("invalid record field name");
  return name;
}
std::string record_literal_key(const Expression& expression) {
  const auto name = member_literal_key(expression);
  if (!record_field_name(name)) throw std::runtime_error("invalid record field name");
  return name;
}
void lower_record_rest(Expression& expression) {
  const auto source = expression.arguments.at(0);
  if (source.kind != "name") throw std::runtime_error("record rest requires a snapshot");
  const std::set<std::string> excluded(expression.fields.begin(), expression.fields.end());
  Expression result{"record-new", "", {}};
  RecordFields fields;
  for (const auto& field : record_fields(source.type)) {
    if (excluded.count(field.first)) continue;
    Expression value{"record-field", field.first, {source}};
    value.type = field.second;
    result.fields.push_back(field.first);
    result.arguments.push_back(value);
    fields.push_back(field);
  }
  result.type = record_type(fields);
  expression = result;
}
bool member_selector_name(const std::string& name) {
  const auto letter = [](char c) { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'; };
  if (name.empty() || name == "_" || !letter(name.front())) return false;
  for (char c : name) if (!letter(c) && !(c >= '0' && c <= '9')) return false;
  return true;
}
bool record_field_name(const std::string& name) {
  if (!member_selector_name(name)) return false;
  const std::set<std::string> reserved = {"break","default","func","interface","select","case","defer","go","map","struct","chan","else","goto","package","switch","const","fallthrough","if","range","type","continue","for","import","return","var"};
  return !reserved.count(name);
}
RecordFields record_fields(const std::string& type) {
  if (class_type_name(type)) return record_fields(class_storage_type(type));
  if (!record_type_name(type)) throw std::runtime_error("field access requires a record");
  if (type.starts_with("record:!")) return compact_fields(type);
  std::size_t position = 0;
  const auto expect = [&](const std::string& token) {
    if (type.compare(position, token.size(), token) != 0) throw std::runtime_error("invalid canonical record type");
    position += token.size();
  };
  const auto quoted = [&]() {
    expect("\""); std::string value;
    while (position < type.size()) {
      auto c = type.at(position++);
      if (c == '"') return value;
      if (c == '\\') {
        if (position == type.size()) throw std::runtime_error("invalid record type escape");
        c = type.at(position++);
        if (c != '\\' && c != '"') throw std::runtime_error("invalid record type escape");
      }
      value += c;
    }
    throw std::runtime_error("unterminated record type");
  };
  RecordFields fields; expect("record:[");
  if (position < type.size() && type.at(position) != ']') {
    while (true) {
      expect("{\"name\":"); const auto name = quoted();
      expect(",\"type\":"); const auto value = quoted(); expect("}");
      fields.emplace_back(name, value);
      if (position == type.size() || type.at(position) != ',') break;
      ++position;
    }
  }
  expect("]");
  if (position != type.size()) throw std::runtime_error("trailing record type data");
  return fields;
}
unsigned value_storage_units(const std::string& type) {
  if (record_type_name(type)) {
    unsigned total = 0;
    for (const auto& field : record_fields(type)) {
      const auto units = value_storage_units(field.second);
      if (total > 4096 - units) throw std::runtime_error("record shape exceeds 4096 storage units");
      total += units;
    }
    return total == 0 ? 1 : total;
  }
  if (!array_element(type).empty()) {
    auto extent = std::stoul(type.substr(6, type.find(':', 6) - 6));
    if (extent == 0) extent = 1;
    const auto units = value_storage_units(array_element(type));
    if (extent > 4096 / units) throw std::runtime_error("aggregate shape exceeds 4096 storage units");
    return static_cast<unsigned>(extent) * units;
  }
  return 1;
}
bool comparable_value_type(const std::string& type) {
  if (record_type_name(type)) {
    for (const auto& field : record_fields(type))
      if (!comparable_value_type(field.second)) return false;
    return true;
  }
  if (!array_element(type).empty()) return comparable_value_type(array_element(type));
  return native_enum_type(type) || integer_type(type) || floating_type(type) || complex_type(type) || type == "bool" || type == "string" ||
      numeric_parameter_type(type) || type.rfind("parameter-comparable:", 0) == 0 || type.rfind("parameter-ordered:", 0) == 0;
}
std::string record_type(RecordFields fields) {
  if (fields.size() > 64) throw std::runtime_error("record field limit exceeded");
  std::sort(fields.begin(), fields.end());
  const bool compact = compact_record(fields);
  std::string out = compact ? "record:!" : "record:[", previous;
  for (const auto& field : fields) {
    if(!channel_element(field.second).empty()) throw std::runtime_error("Channel aggregate storage is not connected");
    if (!shared_atomic_element(field.second).empty()) throw std::runtime_error("Atomic aggregate storage is not connected");
    if (!task_element(field.second).empty()) throw std::runtime_error("Task aggregate storage is not connected");
    if (shared_reference_type(field.second)) throw std::runtime_error("shared/weak aggregate storage is not connected");
    if (!bounded_box_element(field.second).empty()) throw std::runtime_error("bounded Box aggregate storage is not supported yet");
    if (native_object_type(field.second)) throw std::runtime_error("native owner aggregate storage is not supported yet");
    if (!reference_element(field.second).empty()) throw std::runtime_error("Ref fields require a lifetime signature; aggregate storage is not supported");
    if (owned_record_type(field.second)) throw std::runtime_error("nested owning record storage is not supported yet");
    if (!record_field_name(field.first) || field.first == previous) throw std::runtime_error("invalid or duplicate record field: " + field.first);
    if (compact) {
      out += field.first + ":" + std::to_string(field.second.size()) + ":" + field.second;
    } else {
      if (!previous.empty()) out += ",";
      out += "{\"name\":" + json_string(field.first) + ",\"type\":" + json_string(field.second) + "}";
    }
    previous = field.first;
    if (out.size() > 65536) throw std::runtime_error("record type encoding limit exceeded");
  }
  if (!compact) out += "]";
  if (out.size() > 65536) throw std::runtime_error("record type encoding limit exceeded");
  value_storage_units(out); return out;
}
std::string record_field_type(const std::string& type, const std::string& name) {
  for (const auto& field : record_fields(type)) if (field.first == name) return field.second;
  throw std::runtime_error("unknown record field: " + name);
}
void check_record_literal(Expression& expression, const std::string& expected) {
  // Fields of a record literal with a known record type are
  // list-initialized: non-narrowing implicit conversions apply
  // ([dcl.init.list]/7).
  if (!expected.empty() && record_type_name(expected) && !class_type_name(expected)) {
    const auto declared = record_fields(expected);
    for (std::size_t i = 0; i < expression.arguments.size() && i < expression.fields.size(); ++i)
      for (const auto& field : declared)
        if (field.first == expression.fields.at(i) &&
            !convert_list_element(expression.arguments.at(i), field.second))
          throw std::runtime_error("record literal shape/type mismatch for field " + field.first +
              ": expected " + field.second + ", got " + expression.arguments.at(i).type);
  }
  RecordFields fields;
  for (std::size_t i = 0; i < expression.arguments.size(); ++i)
    fields.emplace_back(expression.fields.at(i), expression.arguments.at(i).type);
  expression.type = record_type(fields);
  if (!expected.empty() && expected != expression.type) throw std::runtime_error("record literal shape/type mismatch");
}
}

// @spatial
// @initcheck
