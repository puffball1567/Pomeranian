#pragma once
#include "checking.hpp"
#include <functional>

namespace source_frontend::checking {
bool has_alias_parameters(const std::vector<Parameter>& parameters);
void check_alias_signature(const Function& function);
void bind_alias_parameter(const Parameter& parameter, Binding& binding);
bool alias_temporary_candidate(const Expression& value, const Parameter& parameter);
void check_alias_temporary(Expression& value, const std::string& type, const std::string& mode);
using AliasIndexCheck = std::function<void(Expression&)>;
void check_alias_argument(Expression& value, const Parameter& parameter, const Scope& scope,
                          const AliasIndexCheck& check_index);
using AliasExpressionCheck = std::function<void(Expression&, const std::string&)>;
bool check_local_temporary(Statement& declaration, const AliasExpressionCheck& check);
void check_local_alias(Statement& declaration, Scope& scope, const AliasExpressionCheck& check);
bool check_pointer_read(Expression& value, const Scope& scope);
bool lower_pointer_store(Statement& statement, const Scope& scope);
}
