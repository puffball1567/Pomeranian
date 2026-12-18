#pragma once
#include "syntax.hpp"
#include <set>

namespace source_frontend {
struct SourceImport {
  std::string path;
  std::vector<std::pair<std::string, std::string>> names;
  std::string namespace_alias = {};
  bool reexport = false;
  bool type_only = false;
  bool wildcard = false;
};
struct SourceImports {
  std::vector<Token> tokens;
  std::vector<SourceImport> imports;
  std::vector<SourceImport> cpp_imports;
  std::vector<std::pair<std::string, std::string>> local_exports;
  std::vector<std::pair<std::string, std::string>> local_type_exports;
  std::set<std::string> type_exports;
};
// `import c {` selects a C library. A default import named `c` stays a source import.
bool native_import_at(const std::vector<Token>& tokens, std::size_t index);
// C and C++ libraries have separate namespaces in the binding transport.
std::string native_library_key(const std::string& language, const std::string& library);
std::pair<std::string, std::string> read_c_import_selection(const std::vector<Token>& tokens, std::size_t& position);
SourceImports extract_source_imports(const std::vector<Token>& tokens, std::size_t extra_clauses = 0,
                                     bool collect_cpp = false);
std::map<std::string, std::string> collect_cpp_type_imports(const std::vector<Token>& tokens,
                                                          const CPPTypeBindings& bindings);
}
