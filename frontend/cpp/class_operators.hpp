#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
// Reserved method identities cannot be supplied by the source lexer.
std::string class_operator_name(const std::string& operation);
void prepare_class_operators(std::vector<Function>& functions);
void lower_class_boolean_operand(Expression& expression, std::size_t index,
    const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument);
// The first operand is already checked; each remaining operand is checked
// through ordinary method overload selection and emitted exactly once.
bool lower_class_operator(Expression& expression, const checking::Scope& scope,
    const checking::Signatures& signatures,
    const std::function<void(Expression&, const std::string&)>& check_argument);
}
