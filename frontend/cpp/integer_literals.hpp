#pragma once
#include <string>

namespace source_frontend {
// Returns canonical decimal digits. A nondecimal base or a C++ integer suffix
// is appended as "#<category>" so the parser can type the literal later.
std::string normalize_integer_literal(const std::string& spelling);
// Splits a normalized token into its decimal text and literal category.
std::string split_integer_literal_category(const std::string& token, std::string& category);
// Selects the first type in the C++ [lex.icon] candidate list for the
// category that can represent the (nonnegative) magnitude. A leading minus
// sign is ignored: C++ applies unary minus after typing the literal.
std::string integer_literal_type(const std::string& text, const std::string& category);
// Whether the category's candidate list can contain an unsigned type.
bool integer_literal_may_be_unsigned(const std::string& category);
// Integer widths of the selected C++ data model. This is the single source
// of int/long/long long widths for literal typing and integral promotion.
struct IntegerDataModel { unsigned int_bits, long_bits, long_long_bits; };
// Looks up a data model name (ilp32, lp64, llp64). An empty name selects
// the default hosted target, Linux x86-64 (LP64).
IntegerDataModel integer_data_model_widths(const std::string& data_model);
const IntegerDataModel& integer_data_model();
void set_integer_literal_data_model(const std::string& data_model);
}
