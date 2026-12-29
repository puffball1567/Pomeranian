#pragma once
#include "syntax.hpp"
#include <set>

namespace source_frontend {
inline constexpr std::size_t ClassExpansionTokenLimit = 262144;
struct ClassFieldTokens {
  std::string name;
  std::vector<Token> type, initializer;
};
struct ClassConstructorTokens {
  std::vector<Token> parameters, body;
  std::vector<Token> initializer = {};
  ClassInitializerKind initializer_kind = ClassInitializerKind::none;
  // The constructor omits super(...) and default-initializes its base.
  bool implicit_base = false;
};
// True when the parameter list (including its parentheses) accepts a call
// without arguments, so the constructor is a C++ default constructor.
bool default_constructor_parameters(const std::vector<Token>& parameters);
void extract_constructor_initializer(ClassConstructorTokens& constructor, const std::string& name,
                                     const std::string& base);
// Emit one explicit overload, or the implicit field-order constructor.
void append_class_factory(std::vector<Token>& output, const std::string& name,
                          const std::vector<ClassFieldTokens>& fields,
                          const ClassConstructorTokens* constructor,
                          std::size_t offset,
                          const std::set<std::string>& initialized_readonly_fields = {});
}
