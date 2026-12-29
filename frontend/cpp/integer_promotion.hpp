#pragma once
#include "syntax.hpp"

namespace source_frontend {
bool promotes_to_int(const std::string& type);
// The fixed-width types of C++ int and unsigned int on the selected data model.
std::string promoted_int_type();
std::string promoted_unsigned_int_type();
// The canonical fixed-width type of C++ int in the selected data model.
// Integral promotion and overload ranking take the width of int from here.
std::string cpp_int_type();
// Applies the integral promotions to the operand of unary +, - and ~.
void promote_integer_unary(Expression& expression);
void promote_enum_unary(Expression& expression);
// Applies the integral promotions and usual arithmetic conversions to the
// operands of a binary arithmetic, bitwise, shift or relational operator.
void promote_integer_operands(Expression& expression);
void convert_conditional_arithmetic(Expression& left, Expression& right, const std::string& expected);
// Rejects an integer operation whose operands are all constants when its
// evaluation has undefined behavior in C++ (for example 1 << 40 on int).
void diagnose_constant_integer_operation(const Expression& expression);
// Tests whether an integral constant expression can be represented by a
// fixed-width integer destination without narrowing.
bool integral_constant_fits(const Expression& value, const std::string& target);
// Converts the result of a compound assignment back to the target type
// ([expr.ass]/6).
// Converts an integer module constant initializer to the declared integer
// or floating type, as copy-initialization does.
void convert_module_constant_initializer(Expression& value, const std::string& target);
void convert_compound_result(Expression& value, const std::string& target);
// Converts the RHS to the operation type of an element or field update.
// The backend converts the computed result to the stored element type.
void convert_compound_update_operand(Expression& value, const std::string& element, const std::string& op);
}
