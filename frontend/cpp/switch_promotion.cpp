// @koichiro file
// @spatial file
// @initcheck file
#include "switch_promotion.hpp"
#include "integer_promotion.hpp"
#include "module_constants.hpp"
#include "native_enums.hpp"
#include "scalar_types.hpp"
#include <algorithm>
#include <optional>
#include <stdexcept>
#include <string_view>
#include <utility>

namespace source_frontend {
namespace {
bool concrete_integer(const std::string& type) {
  return integer_type(type) && !integer_parameter_type(type);
}

// Only evaluate closed integer expressions. A case containing a call or a
// local binding must stay in the ordered runtime search.
bool integer_constant(const Expression& e) {
  if (e.type != "bool" && !concrete_integer(e.type)) return false;
  if (e.kind == "boolean" || e.kind == "literal" || e.kind == "typed-constant") return true;
  if (e.kind != "convert" && e.kind != "unary" && e.kind != "binary" && e.kind != "select") return false;
  return std::ranges::all_of(e.arguments, integer_constant);
}

std::optional<Expression> folded_label(const Expression& label) {
  if (!integer_constant(label)) return std::nullopt;
  try {
    return fold_module_constant(label);
  } catch (const std::runtime_error& error) {
    // A closed integer label is a C++ constant expression; undefined
    // behavior makes it ill-formed ([stmt.switch]/2, [expr.const]/5.7).
    if (std::string_view(error.what()).starts_with(constant_undefined_behavior_prefix)) throw;
    // Other evaluation failures keep their original lazy path.
    return std::nullopt;
  }
}
}

Expression promote_switch_subject(Expression subject) {
  lower_unscoped_enum(subject, "");
  if (subject.type == "bool") {
    const auto target = promoted_int_type();
    Expression choice{"select", "", {}, target};
    choice.arguments.push_back(std::move(subject));
    choice.arguments.push_back(Expression{"literal", "1", {}, target});
    choice.arguments.push_back(Expression{"literal", "0", {}, target});
    return choice;
  } else if (promotes_to_int(subject.type)) {
    Expression conversion{"convert", promoted_int_type(), {}, promoted_int_type()};
    conversion.arguments.push_back(std::move(subject));
    return conversion;
  }
  return subject;
}

Expression convert_switch_case(Expression label, const std::string& target) {
  if (!concrete_integer(target)) return label;
  if (const auto folded = folded_label(label)) {
    const auto text = folded->type == "bool" ? (folded->text == "true" ? "1" : "0") : folded->text;
    check_integer_literal(text, target);
    return Expression{"literal", text, {}, target};
  }
  lower_unscoped_enum(label, "");
  if (target == promoted_int_type()) return promote_switch_subject(std::move(label));
  return label;
}
}
