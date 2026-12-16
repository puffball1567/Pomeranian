// @koichiro
#include "syntax.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
Statement lower_pattern_range(const std::string& kind, const Expression& pattern,
    Expression source, std::vector<Statement> body,
    std::size_t ordinal, std::size_t pattern_ordinal) {
  auto value_pattern = pattern;
  std::string index;
  const bool member_entries = source.kind == "member-call" && source.text == "entries";
  const bool indirect_entries = source.kind == "indirect-call" && !source.arguments.empty() &&
      source.arguments.at(0).kind == "record-field" && source.arguments.at(0).text == "entries";
  // Preserve the call until type checking confirms the builtin entries form.
  // Its snapshot can then be elided for indexed iteration without bypassing
  // declared extension lookup or explicit method-argument checks.
  if ((member_entries || indirect_entries) && pattern.kind == "array-pattern") {
    if (source.arguments.size() != 1 || pattern.kind != "array-pattern" ||
        pattern.arguments.size() != 2 || pattern.arguments.at(0).kind != "name" ||
        pattern.arguments.at(1).kind.empty() || pattern.arguments.at(1).kind == "array-rest-binding")
      throw std::runtime_error("entries range requires [index, value-pattern] without holes");
    index = pattern.arguments.at(0).text;
    value_pattern = pattern.arguments.at(1);
  }
  const auto item = "$pattern_range_item_" + std::to_string(ordinal);
  if (pattern.kind == "array-pattern" && index.empty()) {
    Expression pair{"range-pair-source", "", {}};
    pair.arguments.push_back(std::exchange(source, Expression{}));
    source = std::move(pair);
  }
  auto prefix = lower_destructuring(kind, value_pattern, Expression{"name", item, {}}, "", pattern_ordinal);
  body.insert(body.begin(), prefix.begin(), prefix.end());
  return lower_range(kind, item, std::move(source), std::move(body), ordinal, index);
}
Statement lower_range(const std::string& kind, const std::string& name,
                      Expression source, std::vector<Statement> body,
                      std::size_t ordinal, const std::string& index_name) {
  const auto values = "$range_values_" + std::to_string(ordinal);
  const auto index = "$range_index_" + std::to_string(ordinal);
  Statement snapshot; snapshot.kind = "const"; snapshot.name = values;
  snapshot.value = Expression{"range-snapshot", index_name.empty() ? "" : "indexed", {std::move(source)}};
  Statement cursor; cursor.kind = "let"; cursor.name = index; cursor.type = "i64";
  cursor.value = Expression{"literal", "0", {}};
  const Expression position{"name", index, {}};
  const Expression array{"name", values, {}};
  Expression condition{"binary", "<", {position, Expression{"array-len", "", {array}}}};
  Statement advance; advance.kind = "assign"; advance.name = index;
  advance.value = Expression{"binary", "+", {position, Expression{"literal", "1", {}}}};
  Statement binding; binding.kind = kind; binding.name = name;
  binding.value = Expression{"range-index", "", {array, position}};
  // The snapshot is evaluated once outside the per-iteration binding scope.
  body.insert(body.begin(), binding);
  if (!index_name.empty()) {
    Statement index_binding; index_binding.kind = kind; index_binding.name = index_name;
    index_binding.type = "i64"; index_binding.value = position;
    body.insert(body.begin(), index_binding);
  }
  return lower_for({snapshot, cursor}, condition, {advance}, std::move(body));
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
