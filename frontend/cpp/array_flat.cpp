// @koichiro
#include "arrays.hpp"
#include "constant_bounds.hpp"
#include "dynamic_arrays.hpp"
#include "dynamic_array_elements.hpp"
#include "dynamic_concat.hpp"
#include "function_types.hpp"
#include "callable_proofs.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
unsigned long fixed_extent(const std::string& type) {
  return std::stoul(type.substr(6, type.find(':', 6) - 6));
}

void check_flat_map_empty_piece(Expression& value, const std::string& element);

void lower_flat_map_chunk(Expression& value, const std::string& result) {
  if (value.kind == "array-concat" && value.type.empty())
    check_flat_map_empty_piece(value, dynamic_array_element(result));
  if (value.type == result) return;
  if (value.kind == "array-new") {
    value.kind = "dynamic-new";
    check_dynamic_array(value, result);
  } else if (value.kind == "select") {
    lower_flat_map_chunk(value.arguments.at(1), result);
    lower_flat_map_chunk(value.arguments.at(2), result);
    value.type = result;
  } else {
    // A checked fixed value is evaluated once, as in an owning [...value].
    Expression converted{"dynamic-concat", "", {}};
    converted.arguments.reserve(2);
    converted.arguments.push_back(std::exchange(value, Expression{}));
    converted.arguments.push_back(Expression{"dynamic-new", "", {}, result});
    check_dynamic_concat(converted);
    value = std::move(converted);
  }
}
}

std::string fixed_flat_map_chunk_context(const std::string& source, const std::string& result) {
  const auto element = array_element(result);
  if (array_element(source).empty() || element.empty()) return {};
  const auto input_length = fixed_extent(source);
  const auto output_length = fixed_extent(result);
  if (input_length == 0 || output_length % input_length != 0) return {};
  return array_type(std::to_string(output_length / input_length), element);
}

bool fixed_flat_map_owning_context(const std::string& source, const std::string& result) {
  return !dynamic_array_element(result).empty() && dynamic_array_value_element(array_element(source));
}

bool direct_fixed_flat_map(const Expression& value, const std::string& expected) {
  if (value.arguments.size() < 2 || !dynamic_array_value_element(array_element(value.arguments.at(0).type)))
    return false;
  const auto& callback = value.arguments.at(1);
  if (!is_function_type(callback.type)) return false;
  const auto chunk = function_shape(callback.type).result;
  auto element = dynamic_array_element(chunk);
  if (element.empty()) {
    element = array_element(chunk);
    if (element != dynamic_array_element(expected)) return false;
  }
  return dynamic_array_value_element(element) &&
      (structurally_nonnull_callable(callback) || !known_callable_fallback(callback).kind.empty());
}

std::string flat_map_return_context(const Expression& value, const std::string& element,
                                    bool owning_fallback, bool owning_destination) {
  if (value.kind == "select") {
    // On a fixed input with an owning destination, check each arm with
    // its own context. Array-producing calls still receive the owning hint.
    if (owning_fallback) return {};
    const auto left = flat_map_return_context(value.arguments.at(1), element, false, owning_destination);
    if (left.empty()) return {};
    const auto right = flat_map_return_context(value.arguments.at(2), element, false, owning_destination);
    if (right.empty()) return {};
    return left == right ? left : dynamic_array_type(element);
  }
  const auto fallback = owning_fallback ? dynamic_array_type(element) : std::string{};
  if (value.kind != "array-new") return fallback;
  // A spread may already represent a fixed chunk. Its checked operand type
  // determines the shape and avoids introducing a dynamic allocation here.
  for (const auto& item : value.arguments)
    if (item.kind == "array-spread") return fallback;
  if (owning_destination) return flat_map_owning_literal_context(value, element);
  return array_type(std::to_string(value.arguments.size()), element);
}

std::string flat_map_owning_literal_context(const Expression& value, const std::string& element) {
  if (value.arguments.size() > 4096 / value_storage_units(element))
    return dynamic_array_type(element);
  unsigned rank = 1;
  for (auto nested = array_element(element); !nested.empty(); nested = array_element(nested))
    if (++rank > 8) return dynamic_array_type(element);
  return array_type(std::to_string(value.arguments.size()), element);
}

bool compatible_flat_map_chunks(const std::string& left, const std::string& right, const std::string& element) {
  const auto matches = [&](const std::string& type) {
    return array_element(type) == element || dynamic_array_element(type) == element;
  };
  return matches(left) && matches(right);
}

namespace {
std::string flat_map_chunk_element(const std::string& type) {
  auto element = dynamic_array_element(type);
  return element.empty() ? array_element(type) : element;
}

std::string fixed_empty_element(const std::string& type) {
  return type.starts_with("array:0:") ? array_element(type) : std::string{};
}
}

bool flat_map_array_operand(const Expression& value) {
  if (!value.type.empty()) return !flat_map_chunk_element(value.type).empty();
  if (value.kind == "array-new" || value.kind == "array-concat") return true;
  return value.kind == "select" && flat_map_array_operand(value.arguments.at(1)) &&
      flat_map_array_operand(value.arguments.at(2));
}

namespace {
std::string inferred_flat_map_join(const std::string& left, const std::string& right) {
  // An unchecked empty literal supplies no type. Every checked operand must
  // agree exactly with the element supplied by another checked operand.
  const auto element = flat_map_chunk_element(left.empty() ? right : left);
  if (!dynamic_array_value_element(element)) return {};
  if (!left.empty() && !right.empty() && !compatible_flat_map_chunks(left, right, element)) return {};
  return dynamic_array_type(element);
}

void visit_flat_map_returns(std::vector<Statement>& body, const std::function<void(Expression&)>& visit) {
  for (auto& statement : body) {
    if (statement.kind == "return") visit(statement.value);
    visit_flat_map_returns(statement.body, visit);
    visit_flat_map_returns(statement.alternative, visit);
    for (auto& arm : statement.cases) visit_flat_map_returns(arm.body, visit);
  }
}

void merge_flat_map_element(const std::string& checked, std::string& element, bool& conflict) {
  if (checked.empty()) return;
  if (element.empty()) element = checked;
  else if (element != checked) conflict = true;
}

void collect_flat_map_element(const Expression& value, std::string& element, bool& conflict) {
  if (value.kind == "select" && value.type.empty()) {
    collect_flat_map_element(value.arguments.at(1), element, conflict);
    collect_flat_map_element(value.arguments.at(2), element, conflict);
    return;
  }
  if (value.kind == "array-concat" && value.type.empty()) {
    for (const auto& piece : value.arguments) collect_flat_map_element(piece, element, conflict);
    return;
  }
  if (value.kind == "array-new" && value.type.empty()) {
    for (const auto& item : value.arguments) {
      if (item.kind == "array-spread") collect_flat_map_element(item.arguments.at(0), element, conflict);
      else merge_flat_map_element(item.type, element, conflict);
    }
    return;
  }
  merge_flat_map_element(flat_map_chunk_element(value.type), element, conflict);
}

void check_flat_map_literal_segment(Expression& segment, const std::string& element) {
  const auto expected = element.empty() ? std::string{} : flat_map_owning_literal_context(segment, element);
  if (dynamic_array_element(expected).empty()) {
    check_array_literal(segment, expected);
  } else {
    segment.kind = "dynamic-new";
    check_dynamic_array(segment, expected);
  }
}

void resolve_flat_map_value(Expression& value, const std::string& element,
    const std::function<void(Expression&, const std::string&)>& check_literal);

void check_flat_map_empty_piece(Expression& value, const std::string& element) {
  if (value.kind == "array-new") {
    check_flat_map_literal_segment(value, element);
  } else if (value.kind == "select") {
    auto& left = value.arguments.at(1);
    check_flat_map_empty_piece(left, element);
    check_flat_map_empty_piece(value.arguments.at(2), element);
    value.type = left.type;
  } else if (value.kind == "array-concat") {
    for (auto& piece : value.arguments) check_flat_map_empty_piece(piece, element);
    if (!lower_dynamic_concat(value)) check_array_concat(value, element);
  }
}

void match_fixed_empty_chunk(Expression& value, const std::string& other_type) {
  if (!value.type.empty()) return;
  const auto element = fixed_empty_element(other_type);
  if (!element.empty()) check_flat_map_empty_piece(value, element);
}

void resolve_flat_map_concat(Expression& value, const std::string& element,
    const std::function<void(Expression&, const std::string&)>& check_literal) {
  auto context = element;
  bool all_empty = true;
  for (auto& piece : value.arguments) {
    resolve_flat_map_value(piece, context, check_literal);
    if (context.empty()) context = flat_map_chunk_element(piece.type);
    all_empty = all_empty && piece.type.empty();
  }
  if (context.empty() && all_empty) {
    if (value.arguments.size() < 2 || value.arguments.size() > 64)
      throw std::runtime_error("concat requires 2..64 fixed arrays");
    return;
  }
  // Empty operands inherit the element type after their siblings establish it.
  for (auto& piece : value.arguments)
    if (piece.type.empty()) check_flat_map_empty_piece(piece, context);
  if (!lower_dynamic_concat(value)) check_array_concat(value, element);
}

void resolve_flat_map_literal(Expression& value, const std::string& element,
    const std::function<void(Expression&, const std::string&)>& check_literal) {
  lower_array_spreads(value);
  if (value.kind == "array-concat") {
    resolve_flat_map_concat(value, element, check_literal);
    return;
  }
  // Computed items are already checked in their lexical scope.
  for (auto& item : value.arguments)
    if (item.type.empty()) check_literal(item, element);
  check_flat_map_literal_segment(value, element);
}

void resolve_flat_map_value(Expression& value, const std::string& element,
    const std::function<void(Expression&, const std::string&)>& check_literal) {
  if (!value.type.empty()) return;
  if (value.kind == "select") {
    auto& left = value.arguments.at(1);
    auto& right = value.arguments.at(2);
    resolve_flat_map_value(left, element, check_literal);
    resolve_flat_map_value(right, element, check_literal);
    match_fixed_empty_chunk(left, right.type);
    match_fixed_empty_chunk(right, left.type);
    value.type = left.type;
    if (left.type != right.type && !join_flat_map_conditional(value, ""))
      throw std::runtime_error("conditional expression branch type mismatch");
  } else if (value.kind == "array-new" && !value.arguments.empty()) {
    resolve_flat_map_literal(value, element, check_literal);
  } else if (value.kind == "array-concat") {
    resolve_flat_map_concat(value, element, check_literal);
  }
}
bool raw_flat_map_number(const Expression& item) {
  return item.kind == "literal" || item.kind == "floating-literal";
}

bool flat_map_literal_has_numbers(const Expression& literal) {
  if (literal.kind != "array-new") return false;
  for (const auto& item : literal.arguments) {
    if (raw_flat_map_number(item)) return true;
    if (item.kind == "array-spread" && flat_map_literal_has_numbers(item.arguments.at(0))) return true;
  }
  return false;
}

void prepare_flat_map_literal(Expression& value, const std::string& context_element,
    const FlatMapItemChecker& check_item) {
  auto spread_element = context_element;
  for (auto& item : value.arguments) {
    if (raw_flat_map_number(item)) {
      item.type.clear();
    } else if (item.kind == "array-spread") {
      auto& source = item.arguments.at(0);
      // The first spread establishes the same context subsequent segments
      // would receive from an already checked concatenation operand.
      const auto& prefix = value.arguments.front();
      const auto& known = spread_element.empty() && !raw_flat_map_number(prefix) && prefix.kind != "array-spread" ?
          prefix.type : spread_element;
      if (source.kind == "array-new" && (source.arguments.empty() || flat_map_literal_has_numbers(source))) {
        prepare_flat_map_literal(source, known, check_item);
        continue;
      }
      const auto context = source.kind == "array-new" && !known.empty() ?
          flat_map_owning_literal_context(source, known) : std::string{};
      check_item(source, context, true);
      const auto element = flat_map_chunk_element(source.type);
      if (element.empty() && !source.type.empty())
        throw std::runtime_error("flatMap array spread requires a fixed or owning array");
      if (spread_element.empty()) spread_element = element;
    } else {
      check_item(item, spread_element, false);
    }
  }
  value.type.clear();
}
}

bool defer_flat_map_literal(Expression& value, const FlatMapItemChecker& check_item) {
  if (value.kind != "array-new" || (!value.arguments.empty() && !flat_map_literal_has_numbers(value))) return false;
  prepare_flat_map_literal(value, "", check_item);
  return true;
}

std::string resolve_inferred_flat_map_returns(std::vector<Statement>& body,
    const std::function<void(Expression&, const std::string&)>& check_literal) {
  std::string element;
  bool conflict = false;
  visit_flat_map_returns(body, [&](Expression& value) { collect_flat_map_element(value, element, conflict); });
  if (conflict || (!integer_type(element) && !floating_type(element))) element.clear();

  std::string result;
  bool empty_chunk = false;
  visit_flat_map_returns(body, [&](Expression& value) {
    resolve_flat_map_value(value, element, check_literal);
    const auto observed = value.kind.empty() ? "void" : value.type;
    if (observed.empty()) { empty_chunk = true; return; }
    if (result.empty()) { result = observed; return; }
    if (result == observed) return;
    const auto joined = inferred_flat_map_join(result, observed);
    if (joined.empty()) throw std::runtime_error("inconsistent arrow return types: " + result + " and " + observed);
    result = joined;
  });
  if (empty_chunk) {
    if (!fixed_empty_element(result).empty()) {
      visit_flat_map_returns(body, [&](Expression& value) { match_fixed_empty_chunk(value, result); });
    } else {
      result = inferred_flat_map_join("", result);
      if (result.empty()) throw std::runtime_error("empty flatMap chunk needs another return with a known array element type");
    }
  }
  return result;
}

bool join_flat_map_conditional(Expression& value, const std::string& element) {
  auto& left = value.arguments.at(1);
  auto& right = value.arguments.at(2);
  const auto result = element.empty() ? inferred_flat_map_join(left.type, right.type) :
      (compatible_flat_map_chunks(left.type, right.type, element) ? dynamic_array_type(element) : std::string{});
  if (result.empty()) return false;
  lower_flat_map_chunk(left, result);
  lower_flat_map_chunk(right, result);
  value.type = result;
  return true;
}

void lower_flat_map_returns(std::vector<Statement>& body, const std::string& result) {
  visit_flat_map_returns(body, [&](Expression& value) { lower_flat_map_chunk(value, result); });
}

void check_array_flat(Expression& value) {
  if (!value.type_arguments.empty()) throw std::runtime_error("flat does not accept type arguments");
  if (value.arguments.size() != 1 && value.arguments.size() != 2)
    throw std::runtime_error("flat requires a nested array and optional constant depth");
  unsigned depth = 1;
  if (value.arguments.size() == 2) {
    depth = constant_bound(value.arguments.at(1), 1, 7);
  }
  auto result = value.arguments.at(0);
  for (unsigned level = 0; level < depth; ++level) {
    const auto& source = result.type;
    const auto dynamic_row = dynamic_array_element(source);
    const auto row = dynamic_row.empty() ? array_element(source) : dynamic_row;
    const auto dynamic_element = dynamic_array_element(row);
    const auto element = dynamic_element.empty() ? array_element(row) : dynamic_element;
    if (element.empty()) throw std::runtime_error("flat depth requires an array element at each level");
    if (!dynamic_row.empty() || !dynamic_element.empty()) {
      if (!dynamic_array_value_element(element))
        throw std::runtime_error("dynamic flat requires provably copyable value elements");
      result = Expression{"array-flat", "", {result}, dynamic_array_type(element)};
      continue;
    }
    const auto rows = fixed_extent(source);
    const auto columns = fixed_extent(row);
    if (rows > 4096 || columns > 4096 || (columns != 0 && rows > 4096 / columns))
      throw std::runtime_error("flat exceeds 4096 elements");
    const auto type = array_type(std::to_string(rows * columns), element);
    result = Expression{"array-flat", "", {result}, type};
  }
  value = std::move(result);
}
}

// @spatial
// @initcheck
