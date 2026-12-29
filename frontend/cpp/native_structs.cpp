// @koichiro file
// @spatial file
// @initcheck file
#include "native_structs.hpp"
#include "native_unions.hpp"
#include "constant_extents.hpp"
#include "arrays.hpp"
#include "function_types.hpp"
#include "scalar_types.hpp"
#include "value_writes.hpp"
#include <algorithm>
#include <set>
#include <stdexcept>
#include <string_view>

namespace source_frontend {
bool native_struct_type(const std::string& type) { return type.starts_with("native-struct:"); }

bool native_struct_array_type(const std::string& type) {
  if (!type.starts_with("array:")) return false;
  auto element = array_element(type);
  while (element.starts_with("array:")) element = array_element(element);
  return native_struct_type(element);
}

namespace {
bool native_array_member(const std::string& type) {
  if (!type.starts_with("array:")) return false;
  auto leaf = type;
  while (leaf.starts_with("array:")) {
    if (leaf.starts_with("array:0:")) return false;
    leaf = array_element(leaf);
  }
  return native_aggregate_scalar(leaf) || native_struct_type(leaf);
}

unsigned array_member_storage_units(const std::string& type) {
  constexpr unsigned limit = 4096;
  if (type.starts_with("array:")) {
    const auto extent = std::stoul(type.substr(6, type.find(':', 6) - 6));
    const auto units = array_member_storage_units(array_element(type));
    if (extent > limit / units)
      throw std::runtime_error("native array shape exceeds 4096 storage units");
    return static_cast<unsigned>(extent) * units;
  }
  if (!native_struct_type(type)) return 1;
  unsigned total = 0;
  for (const auto& field : native_struct_fields(type)) {
    const auto units = array_member_storage_units(field.second);
    if (total > limit - units)
      throw std::runtime_error("native array shape exceeds 4096 storage units");
    total += units;
  }
  return total == 0 ? 1 : total;
}

void check_native_array_initializer(Expression& value, const std::string& member,
    const std::function<void(Expression&, const std::string&)>& check) {
  if (value.kind != "array-new") throw std::runtime_error("native array member requires an array literal");
  const auto length = std::stoul(member.substr(6, member.find(':', 6) - 6));
  if (value.arguments.size() > length) throw std::runtime_error("native array initializer exceeds member length");
  const auto element = array_element(member);
  for (auto& item : value.arguments) {
    if (native_array_member(element)) {
      check_native_array_initializer(item, element, check);
    } else {
      check(item, element);
      if (item.type != element) throw std::runtime_error("native array initializer element type mismatch");
    }
  }
  value.kind = "native-struct-array-init";
  value.type = member;
}

Expression lower_native_array_selector(const Statement& statement, Expression receiver, std::string field,
    std::size_t& position, std::string element, const std::function<void(Expression&, const std::string&)>& check) {
  std::vector<Expression> operands;
  operands.push_back(std::move(receiver));
  while (native_array_member(element)) {
    if (position == statement.path.size() || !statement.path.at(position).field.empty())
      throw std::runtime_error("native array members require an element assignment through exactly their declared dimensions");
    auto index = statement.path.at(position++).index;
    check(index, "");
    check_array_index(element, index);
    operands.push_back(std::move(index));
    element = array_element(element);
  }
  return Expression{"native-struct-array-read", std::move(field), std::move(operands), std::move(element)};
}
}

unsigned native_struct_storage_units(const std::string& type) {
  return array_member_storage_units(type);
}

std::string native_struct_alignment_type(const std::string& type) {
  if (!native_aggregate_scalar(type) && !native_struct_type(type) && !native_union_type(type) && !native_array_member(type))
    throw std::runtime_error("alignas alignOf requires a scalar, native struct, native union, or nonempty fixed array of scalar or native struct elements");
  if (native_array_member(type)) array_member_storage_units(type);
  // Keep the referenced descriptor free of the alignment list delimiters.
  const auto digit = [](unsigned nibble) { return static_cast<char>(nibble < 10 ? '0' + nibble : 'a' + nibble - 10); };
  std::string result = "@";
  result.reserve(1 + type.size() * 2);
  for (unsigned char byte : type) {
    result += digit(byte >> 4);
    result += digit(byte & 15);
  }
  return result;
}

std::string native_struct_type(const std::string& name, const RecordFields& fields,
                               const std::vector<std::string>& alignments) {
  constexpr std::size_t max_descriptor_bytes = 64 * 1024;
  if (fields.size() > 64) throw std::runtime_error("native struct member limit exceeded");
  std::string out = "native-struct:" + name + ":" + alignment_descriptor(alignments) + "[";
  if (out.size() >= max_descriptor_bytes) throw std::runtime_error("native struct type exceeds 64 KiB");
  std::set<std::string> names;
  for (const auto& field : fields) {
    if (!native_struct_type(field.second) && !native_aggregate_scalar(field.second) && !native_array_member(field.second))
      throw std::runtime_error("native struct members must be scalars, native structs or nonempty fixed arrays of those types");
    if (native_array_member(field.second)) array_member_storage_units(field.second);
    if (!record_field_name(field.first) || !names.insert(field.first).second)
      throw std::runtime_error("invalid or duplicate native struct member: " + field.first);
    if (names.size() > 1) out += ",";
    out += "{\"name\":" + json_string(field.first) + ",\"type\":" + json_string(field.second) + "}";
    // Repeated quoting of inner descriptors grows with nesting. Bound the
    // canonical form while building it, before it reaches KIR.
    if (out.size() >= max_descriptor_bytes) throw std::runtime_error("native struct type exceeds 64 KiB");
  }
  return out + "]";
}

RecordFields native_struct_fields(const std::string& type) {
  constexpr std::string_view prefix = "native-struct:";
  auto separator = type.find(':', prefix.size());
  if (!native_struct_type(type) || separator == std::string::npos)
    throw std::runtime_error("invalid native struct type");
  // An imported C struct carries its C binding before the members.
  if (type.compare(separator + 1, 2, "c=") == 0)
    separator = type.find(':', separator + 1);
  if (separator != std::string::npos && type.compare(separator + 1, 6, "align=") == 0)
    separator = type.find(':', separator + 1);
  if (separator == std::string::npos) throw std::runtime_error("invalid native struct alignment");
  return record_fields("record:" + type.substr(separator + 1));
}

std::string native_struct_field(const std::string& type, const std::string& name) {
  for (const auto& field : native_struct_fields(type))
    if (field.first == name) return field.second;
  throw std::runtime_error("unknown native struct member: " + name);
}

void check_native_struct_initializer(Expression& value, const std::string& type,
    const std::function<void(Expression&, const std::string&)>& check) {
  const auto declarations = native_struct_fields(type);
  std::size_t index = 0;
  for (std::size_t i = 0; i < value.fields.size(); ++i) {
    const auto& name = value.fields.at(i);
    while (index < declarations.size() && declarations.at(index).first != name) ++index;
    if (index == declarations.size())
      throw std::runtime_error("native struct initializer requires named members in declaration order");
    const auto& member = declarations.at(index++).second;
    auto& argument = value.arguments.at(i);
    if (native_array_member(member)) {
      check_native_array_initializer(argument, member, check);
    } else {
      check(argument, member);
      if (argument.type != member) throw std::runtime_error("native struct initializer type mismatch");
    }
  }
  value.kind = "native-struct-new";
  value.type = type;
}

namespace {
bool lower_native_array_path(Expression& result, const Expression& path, const std::string& operation, std::string type) {
  const auto* member = &path;
  std::size_t rank = 0;
  while (member->kind == "array-index") {
    member = &member->arguments.at(0);
    ++rank;
  }
  if (member->kind != "native-struct-read" || !native_array_member(member->type)) return false;
  std::vector<Expression> operands(rank + 1);
  operands.at(0) = member->arguments.at(0);
  const auto* index_expression = &path;
  for (auto i = rank; i != 0; --i) {
    operands.at(i) = index_expression->arguments.at(1);
    index_expression = &index_expression->arguments.at(0);
  }
  result = Expression{operation, member->text, std::move(operands), std::move(type)};
  return true;
}
}

bool native_inline_array_type(const std::string& type) {
  return native_array_member(type);
}

bool lower_native_array_reference(Expression& value) {
  return lower_native_array_path(value, value, "native-struct-array-ref", value.type);
}

void lower_native_struct_array_read(Expression& value) {
  // Intermediate rows stay in the index chain until it reaches an element.
  if (native_aggregate_scalar(value.type) || native_struct_type(value.type))
    lower_native_array_path(value, value, "native-struct-array-read", value.type);
}

bool lower_native_struct_array_length(Expression& value) {
  const auto& path = value.arguments.at(0);
  return native_array_member(path.type) && lower_native_array_path(value, path, "native-struct-array-length", "i64");
}

void lower_native_struct_assignment(Statement& statement, Expression receiver,
    const std::function<void(Expression&, const std::string&)>& check) {
  const bool compound = statement.kind == "value-update";
  if ((!compound && statement.kind != "value-set") || statement.path.empty())
    throw std::runtime_error("native struct requires named member assignment");
  std::size_t position = 0;
  while (position < statement.path.size()) {
    if (native_struct_array_type(receiver.type)) {
      auto index = statement.path.at(position++).index;
      if (index.kind.empty())
        throw std::runtime_error("native struct array assignment requires an index before a member");
      check(index, "");
      check_array_index(receiver.type, index);
      const auto element = array_element(receiver.type);
      receiver = Expression{"array-index", "", {std::move(receiver), std::move(index)}, element};
      continue;
    }
    const auto& field = statement.path.at(position++).field;
    if (field.empty() || !native_struct_type(receiver.type))
      throw std::runtime_error("native struct assignment requires a named member path");
    const auto member = native_struct_field(receiver.type, field);
    if (native_array_member(member)) {
      receiver = lower_native_array_selector(statement, std::move(receiver), field, position, member, check);
      if (position < statement.path.size() && statement.path.at(position).field.empty())
        throw std::runtime_error("native array members require an element assignment through exactly their declared dimensions");
    } else {
      receiver = Expression{"native-struct-read", field, {std::move(receiver)}, member};
    }
  }
  if (receiver.kind == "array-index")
    throw std::runtime_error("native struct array member path requires a named member");
  const bool array = receiver.kind == "native-struct-array-read";
  const bool shift = statement.operation == "<<" || statement.operation == ">>";
  check(statement.value, shift ? "" : receiver.type);
  if (compound) check_value_update(statement, receiver.type);
  else if (statement.value.type != receiver.type)
    throw std::runtime_error(array ? "native array element assignment type mismatch" : "native struct assignment type mismatch");
  receiver.kind = array ? "native-struct-array-write" : "native-struct-write";
  receiver.arguments.push_back(std::move(statement.value));
  receiver.type = "void";
  statement.value = std::move(receiver);
  statement.kind = "discard";
  statement.name.clear();
  statement.path.clear();
}
}
