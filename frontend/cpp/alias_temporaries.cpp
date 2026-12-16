// @koichiro file
// @spatial file
// @initcheck file
#include "local_aliases.hpp"
#include "native_structs.hpp"
#include <stdexcept>

namespace source_frontend::checking {
namespace {
const Expression& source_root(const Expression& value) {
  const auto* root = &value;
  while (root->kind == "record-field" || root->kind == "array-index")
    root = &root->arguments.at(0);
  return *root;
}

// Native member access and built-in C subscripts can extend the enclosing
// object's lifetime. std::array::operator[] returns through a function call.
bool native_temporary_member(const Expression& value) {
  const auto* root = &value;
  while (root->kind == "native-struct-read" || root->kind == "native-struct-array-read" ||
         root->kind == "native-struct-array-ref")
    root = &root->arguments.at(0);
  return root != &value && native_struct_type(root->type) &&
         (root->kind == "call" || root->kind == "native-struct-new");
}
}

// A member of a returned native struct is an xvalue. A projection rooted
// in a name still denotes existing storage and needs the normal alias checks.
bool alias_temporary_candidate(const Expression& value, const Parameter& parameter) {
  const auto& mode = parameter.cpp_alias;
  if (!mode.ends_with("rvalue") && mode != "const-lvalue" && mode != "const-c-array-ref")
    return false;
  const auto& root = source_root(value);
  if (root.kind == "name" || (root.kind == "call" && root.text == "move")) return false;
  if (&root != &value) return root.kind == "call";
  return mode.find("c-array-") == std::string::npos;
}

void check_alias_temporary(Expression& value, const std::string& type, const std::string& mode) {
  const bool raw = value.type.starts_with("array:") && lower_native_array_reference(value);
  if (raw != (mode.find("c-array-") != std::string::npos))
    throw std::runtime_error("temporary array storage requires a matching reference representation");
  if (value.type != type)
    throw std::runtime_error("reference temporary requires an exact type match");
  if (native_temporary_member(value)) return;

  const auto& kind = value.kind;
  if (kind != "literal" && kind != "typed-constant" && kind != "floating-literal" &&
      kind != "boolean" && kind != "binary" && kind != "unary" && kind != "convert" &&
      kind != "call" && kind != "native-struct-new" && kind != "array-new")
    throw std::runtime_error("reference argument requires a temporary value or named storage");
}

bool check_local_temporary(Statement& s, const AliasExpressionCheck& check) {
  if (s.cpp_alias.ends_with("pointer")) return false;
  const bool rvalue = s.cpp_alias.ends_with("rvalue");
  if (rvalue && s.value.kind == "call" && s.value.text == "move" &&
      s.value.arguments.size() == 1 && s.value.type_arguments.empty()) {
    // move applies to existing storage only. It cannot extend a temporary.
    auto storage = std::move(s.value.arguments.front());
    s.value = std::move(storage);
    return false;
  }
  if (source_root(s.value).kind == "name") {
    if (rvalue) throw std::runtime_error("a named rvalue reference initializer requires move(storage)");
    return false;
  }
  if (!rvalue && s.kind != "const") return false;

  check(s.value, s.type);
  check_alias_temporary(s.value, s.type, s.cpp_alias);
  return true;
}
}
