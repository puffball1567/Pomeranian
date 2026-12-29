// @koichiro
#include "native_template_arguments.hpp"
#include "native_objects.hpp"
#include "strings.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
// Nested type descriptors are JSON strings: each level escapes the quotes of
// the level inside it, so level n is preceded by 2^(n-1)-1 backslashes.
unsigned nested_native_levels(const std::string& type) {
  unsigned depth = 0;
  const std::string marker = "cpp-owned:";
  for (auto at = type.find(marker, 1); at != std::string::npos; at = type.find(marker, at + 1)) {
    if (type.at(at - 1) != '"') continue;
    std::size_t slashes = 0;
    while (at >= slashes + 2 && type.at(at - 2 - slashes) == '\\') ++slashes;
    unsigned level = 1;
    while (slashes != 0) { slashes /= 2; ++level; }
    if (level > depth) depth = level;
  }
  return depth;
}
bool member_identifier(const std::string& name) {
  const auto letter = [](char c) { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'; };
  if (name.empty() || !letter(name.front())) return false;
  for (char c : name) if (!letter(c) && !(c >= '0' && c <= '9')) return false;
  return true;
}
using Arguments = std::vector<NativeClassTemplateArgument>;
NativeClassTemplateArgument standard_template(const std::string& header, const std::string& symbol, const std::string& type) {
  return {"type", native_class_template_type(header, symbol, {{"type", type, ""}}), ""};
}
// Returns false when the parameter at prefix.size() has no listed default.
bool standard_default(const std::string& symbol, const Arguments& prefix, NativeClassTemplateArgument& result) {
  const auto n = prefix.size();
  if (n == 0 || prefix.at(0).kind != "type") return false;
  const auto& first = prefix.at(0).type;
  if (symbol == "std::vector" || symbol == "std::deque" || symbol == "std::list" || symbol == "std::forward_list") {
    if (n != 1) return false;
    result = standard_template("memory", "std::allocator", first);
  } else if (symbol == "std::set" || symbol == "std::multiset") {
    if (n == 1) result = standard_template("functional", "std::less", first);
    else if (n == 2) result = standard_template("memory", "std::allocator", first);
    else return false;
  } else if (symbol == "std::map" || symbol == "std::multimap") {
    if (n != 2) return false;
    result = standard_template("functional", "std::less", first);
  } else if (symbol == "std::unordered_set" || symbol == "std::unordered_multiset") {
    if (n == 1) result = standard_template("functional", "std::hash", first);
    else if (n == 2) result = standard_template("functional", "std::equal_to", first);
    else if (n == 3) result = standard_template("memory", "std::allocator", first);
    else return false;
  } else if (symbol == "std::unordered_map" || symbol == "std::unordered_multimap") {
    if (n == 2) result = standard_template("functional", "std::hash", first);
    else if (n == 3) result = standard_template("functional", "std::equal_to", first);
    else return false;
  } else if (symbol == "std::stack" || symbol == "std::queue") {
    if (n != 1) return false;
    result = standard_template("deque", "std::deque", first);
  } else if (symbol == "std::priority_queue") {
    if (n == 1) { result = standard_template("vector", "std::vector", first); return true; }
    // Container::value_type is T for the standard sequence containers.
    if (n != 2 || prefix.at(1).kind != "type") return false;
    const auto& container = prefix.at(1).type;
    if (container != standard_template("vector", "std::vector", first).type &&
        container != standard_template("deque", "std::deque", first).type) return false;
    result = standard_template("functional", "std::less", first);
  } else {
    return false;
  }
  return true;
}
}
bool native_template_class_argument(const std::string& type) {
  return native_object_type(type) && nested_native_levels(type) <= 6;
}
std::vector<NativeClassTemplateArgument> canonical_native_template_arguments(
    const std::string& symbol, std::vector<NativeClassTemplateArgument> arguments) {
  while (!arguments.empty()) {
    const auto last = arguments.back();
    arguments.pop_back();
    NativeClassTemplateArgument value;
    if (!standard_default(symbol, arguments, value) || value.kind != last.kind || value.type != last.type || value.value != last.value) {
      arguments.push_back(last);
      break;
    }
  }
  return arguments;
}
std::vector<std::string> native_member_suffixes(const std::vector<Token>& tokens, std::size_t& position) {
  std::vector<std::string> members;
  while (position + 2 < tokens.size() && tokens.at(position).text == "[" && !tokens.at(position).line_break_before &&
      !tokens.at(position + 1).text.empty() && tokens.at(position + 1).text.front() == '"' && tokens.at(position + 2).text == "]") {
    if (members.size() == 8) throw std::runtime_error("native member type path exceeds 8 names");
    members.push_back(string_literal_value(tokens.at(position + 1).text));
    position += 3;
  }
  return members;
}
std::string native_member_type(const std::string& type, const std::string& member) {
  if (!native_object_type(type) || type.find(",\"templateSpecialization\":[") == std::string::npos)
    throw std::runtime_error("indexed access types require a native C++ class-template specialization");
  if (!member_identifier(member)) throw std::runtime_error("native member type requires a C++ identifier");
  const std::string marker = ",\"member\":\"";
  if (type.find(marker) != std::string::npos) return type.substr(0, type.size() - 2) + "::" + member + "\"}";
  return type.substr(0, type.size() - 1) + marker + member + "\"}";
}
}
// @spatial
// @initcheck
