#pragma once
#include <string>
#include <string_view>

namespace source_frontend {
struct Expression;

std::string standard_module_source(std::string_view name);
bool standard_module_supported(std::string_view name);
std::string standard_numeric_source();
std::string standard_console_source();
bool lower_console_value_call(Expression& value);
void check_console_operation(Expression& value);
std::string standard_text_source();
}
