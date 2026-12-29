// @koichiro file
// @spatial file
// @initcheck file
#include "native_unions.hpp"
#include "constant_extents.hpp"
#include "function_types.hpp"
#include "integer_promotion.hpp"
#include "overload_numeric.hpp"
#include "scalar_types.hpp"
#include "value_writes.hpp"
#include <set>
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool native_union_type(const std::string& type) { return type.starts_with("native-union:"); }

std::string native_union_type(const RecordFields& fields, const std::vector<std::string>& alignments) {
  if (fields.empty()) throw std::runtime_error("native union requires at least one member");
  if (fields.size() > 64) throw std::runtime_error("native union member limit exceeded");
  std::string out = "native-union:" + alignment_descriptor(alignments) + "[";
  if (out.size() > 65535) throw std::runtime_error("native union type encoding limit exceeded");
  std::set<std::string> names;
  for (const auto& field : fields) {
    if (!native_aggregate_scalar(field.second))
      throw std::runtime_error("native union members must be fixed-width integers, floating-point scalars, boolean or scoped C++ enums");
    if (!record_field_name(field.first) || !names.insert(field.first).second)
      throw std::runtime_error("invalid or duplicate native union member: " + field.first);
    if (names.size() > 1) out += ",";
    out += "{\"name\":" + json_string(field.first) + ",\"type\":" + json_string(field.second) + "}";
    if (out.size() > 65535) throw std::runtime_error("native union type encoding limit exceeded");
  }
  return out + "]";
}

std::string native_union_field(const std::string& type, const std::string& field) {
  constexpr std::size_t prefix = sizeof("native-union:") - 1;
  auto start = prefix;
  if (type.compare(prefix, 6, "align=") == 0) {
    const auto separator = type.find(':', prefix);
    if (separator == std::string::npos) throw std::runtime_error("invalid native union alignment");
    start = separator + 1;
  }
  return record_field_type("record:" + type.substr(start), field);
}

void lower_native_union_assignment(Statement& statement, Expression receiver,
    const std::function<void(Expression&, const std::string&)>& check) {
  if (statement.path.size() != 1 || statement.path.front().field.empty())
    throw std::runtime_error("native union requires direct member assignment");
  const auto& field = statement.path.front().field;
  const auto member = native_union_field(receiver.type, field);
  const bool shift = statement.operation == "<<" || statement.operation == ">>";
  const bool update = statement.kind == "value-update";
  check(statement.value, shift ? "" : update ? copy_argument_context(statement.value, member) : member);
  if (update) {
    check_value_update(statement, member);
    // A read in the RHS requires an active member before the write can
    // complete. A plain assignment has no such read and can activate it.
    Expression read{"native-union-read", field, {receiver}, member};
    statement.value = Expression{"binary", statement.operation,
        {std::move(read), std::move(statement.value)}, member};
    promote_integer_operands(statement.value);
    statement.value.type = statement.value.arguments.front().type;
    diagnose_constant_integer_operation(statement.value);
    convert_compound_result(statement.value, member);
  } else if (statement.value.type != member) {
    throw std::runtime_error("native union assignment type mismatch");
  }
  statement.value = Expression{"native-union-write", field,
      {std::move(receiver), std::move(statement.value)}, "void"};
  statement.kind = "discard";
  statement.name.clear();
  statement.path.clear();
  statement.operation.clear();
}
}
