#pragma once
#include "records.hpp"
#include <functional>

namespace source_frontend {
bool native_struct_type(const std::string& type);
bool native_struct_array_type(const std::string& type);
unsigned native_struct_storage_units(const std::string& type);
std::string native_struct_alignment_type(const std::string& type);
std::string native_struct_type(const std::string& name, const RecordFields& fields,
                               const std::vector<std::string>& alignments);
RecordFields native_struct_fields(const std::string& type);
std::string native_struct_field(const std::string& type, const std::string& name);
void check_native_struct_initializer(Expression& value, const std::string& type,
    const std::function<void(Expression&, const std::string&)>& check);
bool native_inline_array_type(const std::string& type);
bool lower_native_array_reference(Expression& value);
void lower_native_struct_array_read(Expression& value);
bool lower_native_struct_array_length(Expression& value);
void lower_native_struct_assignment(Statement& statement, Expression receiver,
    const std::function<void(Expression&, const std::string&)>& check);
}
