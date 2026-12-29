#pragma once
#include "checking.hpp"

namespace source_frontend {
// Prefix of constant-evaluation diagnostics for operations whose behavior C++
// leaves undefined. Such an expression is not a constant expression.
inline constexpr const char* constant_undefined_behavior_prefix = "constant expression has undefined behavior: ";
std::vector<std::string> module_constant_order(const checking::Signatures& signatures);
Expression fold_module_constant(const Expression& expression);
std::vector<std::string> module_constant_dependencies(const Expression& expression, const checking::Signatures& signatures);
Expression check_module_constant_value(const Function& declaration, checking::Signatures& signatures);
std::string check_constant_extent_value(Expression value, checking::Signatures& signatures);
std::string check_constant_alignment_value(Expression value, checking::Signatures& signatures);
}
