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
SourceImports extract_source_imports(const std::vector<Token>& tokens, std::size_t extra_clauses = 0,
                                     bool collect_cpp = false);
std::map<std::string, std::string> collect_cpp_type_imports(const std::vector<Token>& tokens,
                                                          const CPPTypeBindings& bindings);
}
