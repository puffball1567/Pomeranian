// @koichiro file
// @spatial
// @initcheck
#include "constant_integer_conversion.hpp"
#include "constant_floating_values.hpp"
#include "constant_integer_result.hpp"
#include "module_constants.hpp"
#include "records.hpp"
#include <cmath>
#include <optional>
#include <stdexcept>

namespace source_frontend {
namespace {
using namespace constant_integer;

std::optional<Bits> truncated_integer_bits(const Expression& source, const std::string& target) {
  constant_floating::require_environment();
  const double input = source.type == "f32" ? static_cast<double>(constant_floating::read<float>(source))
                                          : constant_floating::read<double>(source);
  if (!std::isfinite(input)) return std::nullopt;

  const bool signed_target = target.front() == 'i';
  const auto upper = std::ldexp(1.0, width(target) - (signed_target ? 1 : 0));
  const auto lower = signed_target ? -upper : 0.0;
  const auto truncated = std::trunc(input);
  // Exclusive power-of-two bounds stay exact even at int64/uint64 limits.
  if (truncated < lower || truncated >= upper) return std::nullopt;
  return truncated < 0
      ? static_cast<Bits>(static_cast<std::int64_t>(truncated)) & mask(target)
      : static_cast<Bits>(truncated);
}
}

Expression fold_truncating_floating_constant(const Expression& expression) {
  const auto bits = truncated_integer_bits(expression.arguments.front(), expression.type);
  if (!bits)
    throw std::runtime_error(std::string(constant_undefined_behavior_prefix) +
                             "floating value is not representable as " + expression.type);
  return constant_integer::integer_literal(*bits, expression.type);
}

bool constant_integer_conversion_kind(const std::string& kind) {
  return kind == "integer-in-range" || kind == "integer-convert-checked" || kind == "integer-convert-saturating" ||
      kind == "float-to-integer";
}

Expression fold_integer_conversion_constant(const Expression& expression) {
  using namespace constant_integer;
  const bool saturating = expression.kind == "integer-convert-saturating";
  const bool range = expression.kind == "integer-in-range";
  const auto target = range ? expression.type_arguments.at(0) :
      saturating ? expression.type : record_field_type(expression.type, "value");
  if (expression.kind == "float-to-integer") {
    const auto bits = truncated_integer_bits(expression.arguments.front(), target);
    return checked_integer_result(expression.type, target, bits.has_value(), bits.value_or(0));
  }

  const auto& source = expression.arguments.front();
  const auto bits = literal_bits(source.text, source.type);
  const auto limit = mask(target);
  const bool signed_target = target.front() == 'i';
  const auto minimum = signed_target ? Bits(1) << (width(target) - 1) : 0;
  const auto maximum = signed_target ? minimum - 1 : limit;
  const bool is_negative = negative(bits, source.type);
  const bool below = is_negative && magnitude(bits, source.type) > minimum;
  const bool above = !is_negative && bits > maximum;
  if (range) return boolean_literal(!below && !above);
  const auto converted = extended(bits, source.type) & limit;
  if (saturating) return integer_literal(below ? minimum : above ? maximum : converted, target);
  return checked_integer_result(expression.type, target, !below && !above, converted);
}
}
