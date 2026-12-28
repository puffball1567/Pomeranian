// @koichiro
#include "value_writes.hpp"
#include "operators.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include <stdexcept>

namespace source_frontend {
// Look ahead without parsing expressions or lifting arrows. Only identifier-
// rooted selector paths containing a field use the mixed-value write path.
bool starts_record_write(const std::vector<Token>& tokens, std::size_t position) {
  const bool prefix = tokens.at(position).text == "++" || tokens.at(position).text == "--";
  if (prefix) ++position;
  ++position;
  bool field = false;
  while (position < tokens.size()) {
    if (tokens.at(position).text == ".") {
      field = true; position += 2;
    } else if (tokens.at(position).text == "[") {
      unsigned brackets = 1; ++position;
      while (position < tokens.size() && brackets) {
        const auto& token = tokens.at(position).text;
        if (!token.empty() && (token.front() == '"' || token.front() == '\'')) field = true;
        if (tokens.at(position).text == "[") ++brackets;
        if (tokens.at(position).text == "]") --brackets;
        ++position;
      }
      if (brackets) return false;
    } else break;
  }
  if (!field || position >= tokens.size()) return false;
  const auto next = value_operator(tokens, position).text;
  return prefix || next == "=" || next == "++" || next == "--" || compound_assignment(next);
}
void check_value_update(const Statement& statement, const std::string& element) {
  if (element == "string" && statement.operation == "+" && statement.value.type == "string") return;
  if ((floating_type(element) || numeric_parameter_type(element)) && floating_arithmetic(statement.operation) && statement.value.type == element) return;
  if (complex_type(element) && floating_arithmetic(statement.operation) && statement.value.type == element) return;
  if (!integer_type(element) || !integer_binary(statement.operation))
    throw std::runtime_error("field compound update requires an integer arithmetic operation");
  if (statement.operation == "<<" || statement.operation == ">>") {
    if (!integer_type(statement.value.type)) throw std::runtime_error("shift count requires an integer");
    if (statement.value.kind == "literal" && statement.value.text.front() == '-' && statement.value.text != "-0")
      throw std::runtime_error("negative constant shift count");
  } else if (statement.value.type != element &&
      (!integer_type(statement.value.type) || integer_parameter_type(element) || integer_parameter_type(statement.value.type)))
    throw std::runtime_error("field update type mismatch");
}
}

// @spatial
// @initcheck
