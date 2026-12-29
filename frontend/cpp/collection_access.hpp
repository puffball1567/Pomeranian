#pragma once
#include "syntax.hpp"
#include <cstddef>

namespace source_frontend {
bool lower_collection_property(Expression& value);
bool builtin_int64_argument(const Expression& call, std::size_t index);
bool sequence_fallback_access(const std::string& kind);
bool sequence_write_operation(const std::string& kind);
std::string sequence_access_element(const std::string& source);
void check_sequence_access(Expression& value);
}
