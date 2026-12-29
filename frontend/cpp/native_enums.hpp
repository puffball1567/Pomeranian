#pragma once
#include "syntax.hpp"
namespace source_frontend {
std::string native_enum_type(const std::string& header,const std::string& symbol,const std::string& underlying, bool unscoped = false);
bool native_enum_type(const std::string& type);
std::string native_enum_underlying(const std::string& type);
std::string unscoped_enum_base(const std::string& type);
void lower_unscoped_enum(Expression& value, const std::string& target);
void check_native_enum(Expression& expression);
bool functions_use_native_enums(const std::vector<Function>& functions);
}
