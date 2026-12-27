#pragma once
#include "syntax.hpp"
#include "source_namespaces.hpp"
#include <map>
#include <set>

namespace source_frontend {
struct SourceTypeExports {
  std::map<std::string, std::string> types, origins;
};
struct SourcePackage {
  std::string root, entry, scope;
};
using SourcePackages = std::map<std::pair<std::string, std::string>, SourcePackage>;
struct ParsedSource {
  std::vector<Function> functions;
  std::set<std::string> declared_types;
  std::map<std::string, Expression> constant_exports = {};
  std::map<std::string, Expression> local_export_constants = {};
  SourceTypeExports type_exports = {};
  std::map<std::string, std::string> source_types = {};
  std::map<std::string, std::string> cpp_type_origins = {};
};
ParsedSource parse_source(const std::vector<Token>& tokens, unsigned pointer_bits,
    const std::string& data_model, const CPPBindings& bindings,
    const std::set<std::string>& imported_names = {},
    const std::map<std::string, Expression>& imported_constants = {},
    const std::set<std::string>& local_export_names = {},
    const std::map<std::string, std::string>& imported_types = {}, const SourceNamespaces& namespaces = {},
    const std::string& native_struct_scope = "");
std::vector<Function> load_source_modules(const std::string& entry_path,
    const std::string& root_path, unsigned pointer_bits, const std::string& data_model,
    const CPPBindings& bindings, const SourcePackages& packages = {}, bool source_locations = false);
std::string source_dependencies(const std::string& entry_path,
    const std::string& root_path, const CPPBindings& bindings,
    const SourcePackages& packages = {});
std::string source_cpp_imports(const std::string& entry_path,
    const std::string& root_path, const SourcePackages& packages);
void bind_source_module(std::vector<Function>& functions,
    const std::map<std::string, std::string>& globals);
}
