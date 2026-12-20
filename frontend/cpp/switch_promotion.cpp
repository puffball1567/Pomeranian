// @koichiro file
// @spatial file
// @initcheck file
#include "switch_promotion.hpp"
#include "module_constants.hpp"
#include "scalar_types.hpp"
#include <algorithm>
#include <optional>
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
bool small_integer(const std::string& type) {
  return type == "i8" || type == "u8" || type == "i16" || type == "u16";
}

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
  } catch (const std::runtime_error&) {
    // A runtime case can be skipped. Keep operations that fail constant
    // evaluation (such as division by zero) on their original lazy path.
    return std::nullopt;
  }
}
}

Expression promote_switch_subject(Expression subject) {
  // The supported C++ data models all have a 32-bit int.
  if (subject.type == "bool") {
    Expression choice{"select", "", {}, "i32"};
    choice.arguments.push_back(std::move(subject));
    choice.arguments.push_back(Expression{"literal", "1", {}, "i32"});
    choice.arguments.push_back(Expression{"literal", "0", {}, "i32"});
    return choice;
  } else if (small_integer(subject.type)) {
    Expression conversion{"convert", "i32", {}, "i32"};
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
  if (target == "i32") return promote_switch_subject(std::move(label));
  return label;
}
}
