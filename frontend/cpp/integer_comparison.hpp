#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool integer_comparison_name(const std::string& name);
void check_integer_comparison(Expression& value);
Expression fold_integer_comparison(const Expression& value);
}
