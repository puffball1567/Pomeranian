#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool floating_math_name(const std::string& name);
void check_floating_math(Expression& expression);
float evaluate_floating_math(const std::string& name, float value);
double evaluate_floating_math(const std::string& name, double value);
}
