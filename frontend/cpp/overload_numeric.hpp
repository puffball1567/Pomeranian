#pragma once
#include "syntax.hpp"

namespace source_frontend {
enum class ArgumentRank { exact, enum_base, promotion, conversion, unavailable };
ArgumentRank overload_rank(const std::string& source, const Parameter& target);
std::string copy_argument_context(const Expression& argument, const std::string& target);
Expression convert_overload_argument(Expression argument, const std::string& target);
// Applies a C++ implicit standard conversion sequence between arithmetic,
// boolean and unscoped enumeration types ([conv.prom], [conv.integral],
// [conv.fpconv], [conv.fpint], [conv.bool]) as used by copy-initialization.
// Returns false, leaving the value unchanged, when no such sequence exists.
bool convert_implicitly(Expression& value, const std::string& target);
// Applies an implicit conversion allowed in list-initialization: it must not
// be narrowing ([dcl.init.list]/7). Integer literals are typed from their
// element context before this check, so the constant-expression exception
// for literals that fit is handled by literal typing. Other constant
// expressions are judged by type alone.
bool convert_list_element(Expression& value, const std::string& target);
}
