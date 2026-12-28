#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool constant_integer_conversion_kind(const std::string& kind);
Expression fold_integer_conversion_constant(const Expression& expression);
Expression fold_truncating_floating_constant(const Expression& expression);
}
