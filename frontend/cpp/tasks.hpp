#pragma once
#include "syntax.hpp"
#include <cstddef>

namespace source_frontend {
// std::async forwards each argument as an independent copy; the source
// surface keeps a small fixed limit so worker signatures stay explicit.
inline constexpr std::size_t max_task_arguments = 8;
std::string task_type(const std::string& result);
std::string task_element(const std::string& type);
void check_task(Expression& value, const std::string& expected);
bool functions_use_tasks(const std::vector<Function>& functions);
}
