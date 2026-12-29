#pragma once
#include "syntax.hpp"

namespace source_frontend {
Expression promote_switch_subject(Expression subject);
Expression convert_switch_case(Expression label, const std::string& target);
}
