#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend {
using CheckOverloadArgument = std::function<void(Expression&, const std::string&)>;
// A method skips its already-checked receiver; an ordinary call checks all
// arguments. Both rank conversions across the complete supplied argument list.
std::string select_fixed_overload(Expression& call,
    const std::vector<std::string>& candidates, std::size_t first_argument,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument,
    const std::string& diagnostic_name);
}
