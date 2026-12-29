#pragma once
#include "native_class_templates.hpp"
#include <string>
#include <vector>

namespace source_frontend {
// A native class type used as a template argument, up to six nested levels.
bool native_template_class_argument(const std::string& type);
// Removes trailing arguments equal to the C++ standard library defaults.
std::vector<NativeClassTemplateArgument> canonical_native_template_arguments(
    const std::string& symbol, std::vector<NativeClassTemplateArgument> arguments);
// Parses T["member"] suffixes of a type.
std::vector<std::string> native_member_suffixes(const std::vector<Token>& tokens, std::size_t& position);
// Names a member type of a native class-template specialization.
std::string native_member_type(const std::string& type, const std::string& member);
}
