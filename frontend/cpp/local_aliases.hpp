#pragma once
#include "checking.hpp"

namespace source_frontend::checking {
void check_local_alias(Statement& declaration, Scope& scope);
bool check_pointer_read(Expression& value, const Scope& scope);
bool lower_pointer_store(Statement& statement, const Scope& scope);
}
