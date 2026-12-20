#pragma once
#include "syntax.hpp"

namespace source_frontend {
enum class ArgumentRank { exact, promotion, conversion, unavailable };
ArgumentRank overload_rank(const std::string& source, const Parameter& target);
Expression convert_overload_argument(Expression argument, const std::string& target);
}
