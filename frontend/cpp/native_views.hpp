#pragma once
#include "checking.hpp"
#include <functional>
#include <string>

// std::span views over Array<T> (std::vector<T>) and [N]T (std::array<T, N>)
// storage, and the mapped std::vector members. KIR tracks each view's origin
// and rejects uses after an operation that may invalidate it.
namespace source_frontend {
std::string native_span_type(const std::string& element, const std::string& extent);
std::string native_span_element(const std::string& type);
bool native_span_type(const std::string& type);
}

namespace source_frontend::checking {
using NativeViewCheck = std::function<void(Expression&, const std::string&)>;
// Converts a named container to a std::span initializer for a span target.
bool convert_native_view(Expression& value, const std::string& target);
// s[i] reads through a span.
bool lower_native_span_read(Expression& expr);
// s.size() and the mapped std::vector members.
bool lower_native_view_member(Expression& expr, const Scope& scope, const NativeViewCheck& check);
// s[i] = x and s[i] op= x through a span.
bool lower_native_span_write(Statement& s, const Scope& scope, const NativeViewCheck& check);
}
