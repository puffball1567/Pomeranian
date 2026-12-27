#pragma once
#include "class_factories.hpp"
#include <map>
#include <set>

namespace source_frontend {
struct ClassModule {
  std::vector<Token> tokens;
  std::set<std::string> names;
  std::map<std::string, std::vector<ClassFieldTokens>> base_fields;
  std::set<std::string> explicit_constructors;
  // Base classes with at least one constructor callable without arguments.
  std::set<std::string> default_constructors = {};
  std::map<std::string, std::string> bases;
  std::map<std::string, std::set<std::string>> virtuals, overrides;
  std::map<std::string, std::set<std::string>> readonly_fields = {};
};
// Value classes have nominal source identity and automatically owned fields.
ClassModule expand_value_classes(const std::vector<Token>& tokens);
bool class_type_name(const std::string& type);
std::string class_storage_type(const std::string& type);
std::string class_type(const std::string& name, const std::string& storage);
std::string erase_class_types(const std::string& type);
void erase_class_types(std::vector<Function>& functions);
void lower_class_destructors(std::vector<Function>& functions);
struct ClassConstructorInitializer {
  ClassInitializerKind kind = ClassInitializerKind::none;
  std::string type;
  Expression value = {};
  std::set<std::string> readonly_fields = {};
};
void lower_class_constructor(Function& function, std::vector<Function>& helpers,
                             ClassConstructorInitializer initializer);
void check_constructor_delegation(const std::vector<Function>& functions);
// Split mixed completion/continuation arms without widening lexical scopes.
void split_constructor_continuations(std::vector<Statement>& body);
struct ConstructorInitialization {
  std::vector<std::string> fields;
  Expression value;
  std::vector<std::vector<Statement>> leaves = {};
};
// Recognize complete assignment-only decision trees without changing scopes.
bool extract_constructor_initialization(const Statement& statement,
                                        ConstructorInitialization& result);
bool extract_constructor_leaf_initialization(const Statement& statement,
                                             ConstructorInitialization& result,
                                             const std::set<std::string>& initialized = {},
                                             bool handled = false,
                                             const std::set<std::string>& locals = {});
bool extract_constructor_try_initialization(const Statement& statement,
                                            ConstructorInitialization& result,
                                            const std::set<std::string>& initialized);
bool extract_constructor_switch_initialization(const Statement& statement,
                                               ConstructorInitialization& result,
                                               const std::set<std::string>& initialized);
}
