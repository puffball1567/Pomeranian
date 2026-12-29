// @koichiro
#include "numeric_conversion.hpp"
#include "floating_point.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
bool lower_numeric_update_unit(Expression& expression, const std::string& expected) {
  if (expression.kind != "update-unit") return false;
  if (!numeric_type(expected) && !numeric_parameter_type(expected))
    throw std::runtime_error("increment/decrement requires a numeric value with sufficient constraints");
  expression = Expression{"convert", expected, {Expression{"literal", "1", {}}}, expected};
  return true;
}
void check_numeric_conversion(Expression& expression) {
  if (expression.arguments.size() != 1 || !expression.type_arguments.empty())
    throw std::runtime_error("numeric conversion requires one operand without type arguments");
  const auto& input = expression.arguments.at(0).type;
  const auto& target = expression.text;
  const bool integer_conversion = integer_type(target) && integer_type(input);
  const bool floating_conversion = (floating_type(target) || floating_parameter_type(target)) && (numeric_type(input) || numeric_parameter_type(input));
  const bool number_target = target.rfind("parameter-number:", 0) == 0;
  const bool common_conversion = number_target && (integer_type(input) || target == input);
  // A floating-integral conversion truncates toward zero ([conv.fpint]).
  // tryInteger remains the checked alternative for values that may not fit.
  const bool truncating_conversion = integer_type(target) && !integer_parameter_type(target) && floating_type(input);
  if (!integer_conversion && !floating_conversion && !common_conversion && !truncating_conversion)
    throw std::runtime_error("numeric conversion lacks sufficient source/target constraints");
  expression.type = target;
}
}

// @spatial
// @initcheck
