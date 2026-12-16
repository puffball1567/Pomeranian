#pragma once
#include "syntax.hpp"
namespace source_frontend {
bool bit_count_name(const std::string& name);
bool bit_transform_name(const std::string& name);
void check_bit_transform(Expression& expression);
bool bit_shape_name(const std::string& name);
void check_bit_shape(Expression& expression);
}
