// @koichiro
#include "constant_aggregates.hpp"
#include "module_constants.hpp"
#include "tuple_types.hpp"
#include "constant_floating.hpp"
#include "floating_point.hpp"
#include <algorithm>
#include <charconv>
#include <cstdint>
#include <map>
#include <stdexcept>

namespace source_frontend {
namespace {
bool aggregate(const Expression& value) {
  return value.kind == "array-new" || value.kind == "record-new";
}
// Limit aggregate expansion independently of the ordinary type-shape limit.
// Charge every copied string value and native enum member spelling.
struct Budget {
  std::size_t nodes = 65535, bytes = 65536;
  void consume(const Expression& value) {
    if (nodes == 0) throw std::runtime_error("module constant exceeds 65536 value nodes");
    --nodes;
    if (value.kind == "string-literal" || value.kind == "enum-member") {
      const auto size = value.kind == "string-literal" ? value.text.size() / 2 : value.text.size();
      if (size > bytes) throw std::runtime_error("module constant aggregate exceeds 65536 string/member bytes");
      bytes -= size;
    }
    for (const auto& item : value.arguments) consume(item);
  }
};
struct Builder {
  Expression value;
  Budget budget;
  explicit Builder(const std::string& type, bool record = false)
      : value{record ? "record-new" : "array-new", "", {}, type} {}
  void append(const Expression& item, const std::string& field = "") {
    budget.consume(item);
    value.arguments.push_back(item);
    if (value.kind == "record-new") value.fields.push_back(field);
  }
};
std::size_t position(const Expression& value, std::size_t maximum, bool endpoint = false) {
  std::size_t result = 0;
  const auto parsed = std::from_chars(value.text.data(), value.text.data() + value.text.size(), result);
  if (parsed.ec != std::errc{} || parsed.ptr != value.text.data() + value.text.size() ||
      result > maximum || (!endpoint && result == maximum))
    throw std::runtime_error("module constant array index out of bounds");
  return result;
}
bool equal(const Expression& a, const Expression& b) {
  if (a.type != b.type) return false;
  if (a.kind == "enum-member" || b.kind == "enum-member")
    throw std::runtime_error("module constant comparison requires native enum values to be compared at runtime");
  if (floating_type(a.type)) return equal_floating_constants(a, b);
  if (a.text != b.text || a.fields != b.fields || a.arguments.size() != b.arguments.size()) return false;
  for (std::size_t i = 0; i < a.arguments.size(); ++i)
    if (!equal(a.arguments.at(i), b.arguments.at(i))) return false;
  return true;
}
Expression integer(std::int64_t value) { return Expression{"literal", std::to_string(value), {}, "i64"}; }
Expression boolean(bool value) { return Expression{"boolean", value ? "true" : "false", {}, "bool"}; }
}
Expression build_positional_constant(const std::string& type, bool record,
    const std::vector<std::reference_wrapper<const Expression>>& items) {
  Builder result(type, record);
  for (std::size_t i = 0; i < items.size(); ++i)
    result.append(items.at(i).get(), record ? tuple_field_name(i) : "");
  return result.value;
}
bool constant_aggregate_builtin(const std::string& name) {
  return name == "concat" || name == "repeat" || name == "flat" || name == "toReversed" ||
      name == "withElement" || name == "toSorted" || name == "toSpliced";
}
bool constant_aggregate_operation(const Expression& expression) {
  return expression.kind.rfind("array-", 0) == 0 || expression.kind.rfind("record-", 0) == 0 ||
      (expression.kind == "binary" && aggregate(expression.arguments.at(0)));
}
Expression fold_aggregate_constant(const Expression& expression) {
  const auto& kind = expression.kind;
  const auto& args = expression.arguments;
  if (kind == "binary") return boolean(equal(args.at(0), args.at(1)) == (expression.text == "=="));
  if (kind == "record-new" || kind == "record-merge") {
    std::map<std::string, Expression> fields;
    if (kind == "record-new") {
      for (std::size_t i = 0; i < args.size(); ++i) fields.emplace(expression.fields.at(i), args.at(i));
    } else {
      for (const auto& piece : args)
        for (std::size_t i = 0; i < piece.arguments.size(); ++i) fields[piece.fields.at(i)] = piece.arguments.at(i);
    }
    Builder result(expression.type, true);
    for (const auto& [name, value] : fields) result.append(value, name);
    return result.value;
  }
  if (kind == "record-field") {
    const auto& record = args.at(0);
    for (std::size_t i = 0; i < record.fields.size(); ++i)
      if (record.fields.at(i) == expression.text) return record.arguments.at(i);
    throw std::runtime_error("unknown module constant record field");
  }
  if (kind == "array-len") return integer(static_cast<std::int64_t>(args.at(0).arguments.size()));
  if (kind == "array-index") return args.at(0).arguments.at(position(args.at(1), args.at(0).arguments.size()));
  if (kind == "array-index-of" || kind == "array-last-index-of" || kind == "array-includes-value") {
    std::int64_t found = -1;
    const auto& items = args.at(0).arguments;
    const auto count = static_cast<std::int64_t>(items.size());
    const bool reverse = kind == "array-last-index-of";
    std::int64_t start = reverse ? count - 1 : 0;
    if (args.size() == 3) {
      const auto& text = args.at(2).text;
      const auto parsed = std::from_chars(text.data(), text.data() + text.size(), start);
      if (parsed.ec != std::errc{} || parsed.ptr != text.data() + text.size())
        throw std::runtime_error("invalid module constant array search start");
    }
    // Normalize by comparisons before arithmetic, including signed extremes.
    if (start < 0) start = start < -count ? (reverse ? -1 : 0) : count + start;
    else if (start >= count) start = reverse ? count - 1 : count;
    for (auto i = start; i >= 0 && i < count; i += reverse ? -1 : 1) {
      if (!equal(items.at(static_cast<std::size_t>(i)), args.at(1))) continue;
      found = i;
      break;
    }
    return kind == "array-includes-value" ? boolean(found >= 0) : integer(found);
  }
  Builder result(expression.type);
  if (kind == "array-new") {
    for (const auto& item : args) result.append(item);
  } else if (kind == "array-concat" || kind == "array-flat") {
    const auto& pieces = kind == "array-flat" ? args.at(0).arguments : args;
    for (const auto& piece : pieces) for (const auto& item : piece.arguments) result.append(item);
  } else if (kind == "array-repeat") {
    const auto count = position(args.at(1), 4096, true);
    for (std::size_t i = 0; i < count; ++i) result.append(args.at(0));
  } else if (kind == "array-slice") {
    const auto& items = args.at(0).arguments;
    const auto begin = position(args.at(1), items.size(), true), end = position(args.at(2), items.size(), true);
    if (begin > end) throw std::runtime_error("module constant array slice is reversed");
    for (auto i = begin; i < end; ++i) result.append(items.at(i));
  } else if (kind == "array-splice") {
    const auto& items = args.at(0).arguments;
    const auto start = position(args.at(1), items.size(), true);
    const auto removed = position(args.at(2), items.size() - start, true);
    for (std::size_t i = 0; i < start; ++i) result.append(items.at(i));
    for (std::size_t i = 3; i < args.size(); ++i) result.append(args.at(i));
    for (auto i = start + removed; i < items.size(); ++i) result.append(items.at(i));
  } else if (kind == "array-with") {
    const auto& items = args.at(0).arguments;
    const auto index = position(args.at(1), items.size());
    for (std::size_t i = 0; i < items.size(); ++i) result.append(i == index ? args.at(2) : items.at(i));
  } else if (kind == "array-reversed" || kind == "array-sorted") {
    for (const auto& item : args.at(0).arguments) result.append(item);
    if (kind == "array-reversed") std::reverse(result.value.arguments.begin(), result.value.arguments.end());
    else std::stable_sort(result.value.arguments.begin(), result.value.arguments.end(), [](const Expression& a, const Expression& b) {
      const auto op = a.type == "string" ? "string-less" : "binary";
      if (a.type == "bool") return a.text == "false" && b.text == "true";
      return fold_module_constant(Expression{op, "<", {a, b}, "bool"}).text == "true";
    });
  } else throw std::runtime_error("unsupported module constant aggregate operation: " + kind);
  return result.value;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
