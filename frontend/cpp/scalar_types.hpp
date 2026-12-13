#pragma once
#include <string>

namespace source_frontend {
std::string source_scalar_type(const std::string& name);
bool integer_type(const std::string& type);
bool integer_parameter_type(const std::string& type);
bool numeric_parameter_type(const std::string& type);
bool floating_parameter_type(const std::string& type);
bool signed_integer_type(const std::string& type);
bool unsigned_integer_type(const std::string& type);
bool native_aggregate_scalar(const std::string& type);
bool literal_fits(const std::string& text, const std::string& type);
void check_integer_literal(const std::string& text, const std::string& type);
}
