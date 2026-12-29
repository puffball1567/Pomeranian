// @koichiro
#include "class_operators.hpp"
#include "classes.hpp"
#include "arrays.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "native_enums.hpp"
#include "value_methods.hpp"
#include <map>
#include <set>
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
const std::map<std::string, std::string> names{
 {"as","as"},{"+","add"},{"-","subtract"},{"*","multiply"},{"/","divide"},{"%","remainder"},
 {"&","and"},{"|","or"},{"^","xor"},{"<<","left"},{">>","right"},
 {"==","equal"},{"!=","not_equal"},{"<","less"},{"<=","less_equal"},
 {">","greater"},{">=","greater_equal"},{"!","not"},{"~","complement"}
};
bool plain_value(const std::string& type, unsigned depth = 0) {
 if (depth > 32) throw std::runtime_error("class operator value nesting limit exceeded");
 if (type == "bool" || (integer_type(type) && !integer_parameter_type(type)) || floating_type(type) || native_enum_type(type)) return true;
 const auto element = array_element(type);
 if (!element.empty()) return plain_value(element, depth + 1);
 if (record_type_name(type)) {
  for (const auto& field : record_fields(type)) if (!plain_value(field.second, depth + 1)) return false;
  return true;
 }
 return false;
}
bool has_operator(const std::string& name, const std::string& receiver,
                  const checking::Signatures& signatures) {
 for (const auto& [target, signature] : signatures)
  if (signature.class_member && signature.value_method && signature.value_method_name == name &&
      !signature.parameters.empty() && signature.parameters.front().type == receiver) return true;
 return false;
}
}
std::string class_operator_name(const std::string& operation) {
 const auto found = names.find(operation);
 return found == names.end() ? "" : "$operator_" + found->second;
}
void prepare_class_operators(std::vector<Function>& functions) {
 for (auto& fn : functions) {
  if (fn.value_method_name.rfind("$operator_", 0) != 0) continue;
  if (!fn.class_member || !fn.value_method || fn.parameters.empty() ||
      !class_type_name(fn.parameters.front().type) || fn.c_export || fn.public_export ||
      fn.rest_parameter || !fn.type_parameters.empty())
   throw std::runtime_error("class operator requires a nongeneric instance declaration");
  std::string operation;
  for (const auto& [token, name] : names) if (fn.value_method_name == "$operator_" + name) operation = token;
  const auto count = fn.parameters.size();
  if (operation == "as") {
   if (count != 1 || (fn.result_type != "bool" && !numeric_type(fn.result_type)))
    throw std::runtime_error("operator as requires no arguments and a numeric or boolean result");
   // Target aliases have already resolved. Equivalent spellings must collide.
   fn.value_method_name += "_" + fn.result_type;
   fn.name += "_" + fn.result_type;
  }
  const bool unary = count == 1 && (operation == "as" || operation == "+" || operation == "-" || operation == "!" || operation == "~");
  const bool binary = count == 2 && !operation.empty() && operation != "!" && operation != "~";
  if (!unary && !binary) throw std::runtime_error("invalid class operator operand count");
  const bool predicate = operation == "!" || operation == "==" || operation == "!=" ||
      operation == "<" || operation == "<=" || operation == ">" || operation == ">=";
  if (predicate && fn.result_type != "bool") throw std::runtime_error("comparison and logical-not class operators require boolean results");
  if (!plain_value(fn.result_type)) throw std::runtime_error("class operator result requires a fixed nonallocating value");
  for (const auto& parameter : fn.parameters)
   if (!parameter.default_value.kind.empty() || !plain_value(parameter.type))
    throw std::runtime_error("class operator operands require fixed nonallocating values without defaults");
 }
}
// Only boolean contexts select an explicit operator bool without a cast.
// Handle the operand in place so the RHS of && and || stays conditional.
void lower_class_boolean_operand(Expression& expression, std::size_t index,
    const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument) {
 const bool condition = expression.kind == "decision-boolean" ||
     (expression.kind == "select" && index == 0) ||
     (expression.kind == "unary" && expression.text == "!") ||
     (expression.kind == "binary" && (expression.text == "&&" || expression.text == "||"));
 if (!condition) return;
 auto& value = expression.arguments.at(index);
 if (!class_type_name(value.type) || !has_operator("$operator_as_bool", value.type, signatures)) return;
 Expression cast{"convert", "bool", {}, "bool"};
 auto& checked = cast.arguments.emplace_back(Expression{"checked-value", "", {}, value.type});
 checked.arguments.push_back(std::exchange(value, Expression{}));
 value = std::move(cast);
 check_argument(value, "bool");
}

bool lower_class_operator(Expression& expression, const checking::Scope& scope,
    const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument) {
 if ((expression.kind != "unary" && expression.kind != "binary" && expression.kind != "convert") || expression.arguments.empty() ||
     !class_type_name(expression.arguments.front().type)) return false;
 const bool conversion = expression.kind == "convert";
 auto name = conversion ? "$operator_as_" + expression.text : class_operator_name(expression.text);
 if (name.empty()) return false;
 const auto receiver = expression.arguments.front().type;
 bool negate = false;
 if (!has_operator(name, receiver, signatures)) {
  if (conversion) throw std::runtime_error("no exact operator as for the requested type");
  // Preserve C++20's != rewrite for a declared == when != is absent.
  if (expression.text != "!=" || !has_operator(class_operator_name("=="), receiver, signatures)) return false;
  name = class_operator_name("=="); negate = true;
 }
 expression.kind = "member-call"; expression.text = name;
 lower_value_method_call(expression, scope, signatures, check_argument);
 if (negate) {
  check_argument(expression, "bool");
  Expression negated{"unary", "!", {}, "bool"};
  auto& checked = negated.arguments.emplace_back(Expression{"checked-value", "", {}, "bool"});
  checked.arguments.push_back(std::exchange(expression, Expression{}));
  expression = std::move(negated);
 }
 return true;
}
}
// @spatial
// @initcheck
// @koichiro
