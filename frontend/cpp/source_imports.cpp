// @koichiro
#include "source_imports.hpp"
#include "source_stdlib.hpp"
#include "strings.hpp"
#include "type_aliases.hpp"
#include "terminators.hpp"
#include <stdexcept>

namespace source_frontend {
bool native_import_at(const std::vector<Token>& tokens, std::size_t index) {
  if (index >= tokens.size() || tokens.at(index).text != "import" || index + 1 >= tokens.size()) return false;
  if (tokens.at(index + 1).text == "cpp") return true;
  return tokens.at(index + 1).text == "c" && index + 2 < tokens.size() && tokens.at(index + 2).text == "{";
}

std::string native_library_key(const std::string& language, const std::string& library) {
  return language == "c" ? "c:" + library : library;
}

std::pair<std::string, std::string> read_c_import_selection(const std::vector<Token>& tokens, std::size_t& position) {
  const auto letter = [](char c) { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'; };
  if (position >= tokens.size() || tokens.at(position).text.empty() || !letter(tokens.at(position).text.front()))
    throw std::runtime_error("C import requires a C identifier");
  const auto original = tokens.at(position++).text;
  auto alias = original;
  const bool has_alias = position < tokens.size() && tokens.at(position).text == "as";
  if (has_alias) {
    if (++position >= tokens.size()) throw std::runtime_error("C import requires a local name after 'as'");
    alias = tokens.at(position++).text;
  }
  if (!source_alias_identifier(alias)) {
    if (has_alias) throw std::runtime_error("invalid local name for C import: " + alias);
    throw std::runtime_error("C import name '" + original + "' requires a local alias");
  }
  return {original, alias};
}

SourceImports extract_source_imports(const std::vector<Token>& tokens, std::size_t extra_clauses, bool collect_cpp) {
  SourceImports out;
  std::vector<std::string> closing;
  bool boundary = true;
  // Source dependency edges are bounded by source bytes and import depth.
  // Keep the separate budget for local publication and native discovery.
  std::size_t clauses = extra_clauses;
  if (clauses > 256) throw std::runtime_error("source module exceeds 256 local export/native import declarations");
  for (std::size_t i = 0; i < tokens.size(); ++i) {
    const auto& token = tokens.at(i);
    const bool typed_clause = token.text == "export" && i + 2 < tokens.size() &&
        tokens.at(i + 1).text == "type" && (tokens.at(i + 2).text == "{" || tokens.at(i + 2).text == "*");
    if (!typed_clause && token.text == "export" && i + 1 < tokens.size() && tokens.at(i + 1).text == "type") {
      if (!closing.empty() || (!boundary && !token.line_break_before))
        throw std::runtime_error("source type exports must be top-level declarations");
      if (i + 3 >= tokens.size() || !source_alias_identifier(tokens.at(i + 2).text) || tokens.at(i + 3).text != "=")
        throw std::runtime_error("source type export requires type Name = Type");
      if (!out.type_exports.insert(tokens.at(i + 2).text).second)
        throw std::runtime_error("duplicate source type export: " + tokens.at(i + 2).text);
      auto type_token = tokens.at(++i);
      type_token.line_break_before = type_token.line_break_before || token.line_break_before;
      out.tokens.push_back(std::move(type_token));
      boundary = false;
      continue;
    }
    const bool reexport = typed_clause || (token.text == "export" && i + 1 < tokens.size() &&
        (tokens.at(i + 1).text == "{" || tokens.at(i + 1).text == "*"));
    const bool native = native_import_at(tokens, i);
    const bool c_import = native && tokens.at(i + 1).text == "c";
    if (reexport || (token.text == "import" && i + 1 < tokens.size() && (!native || collect_cpp))) {
      if (!closing.empty()) throw std::runtime_error("source imports must be top-level declarations");
      if (!boundary && !token.line_break_before) throw std::runtime_error("source import requires a declaration boundary");
      SourceImport item;
      item.reexport = reexport;
      auto p = i + 1;
      if (native) ++p;
      if (!native && p < tokens.size() && tokens.at(p).text == "type") { item.type_only = true; ++p; }
      item.wildcard = reexport && p < tokens.size() && tokens.at(p).text == "*";
      const auto expect = [&](const std::string& spelling) {
        if (p >= tokens.size() || tokens.at(p).text != spelling) throw std::runtime_error("source import expected '" + spelling + "'");
        ++p;
      };
      const auto name = [&](bool allow_default = false) {
        if (p >= tokens.size() || (!source_alias_identifier(tokens.at(p).text) && !(allow_default && tokens.at(p).text == "default")))
          throw std::runtime_error("source import requires an identifier");
        return tokens.at(p++).text;
      };
      if (item.wildcard) {
        ++p;
        if (p < tokens.size() && tokens.at(p).text == "as") { ++p; item.namespace_alias = name(true); }
      }
      else {
        bool named = true;
        if (!native && !reexport && p < tokens.size() && tokens.at(p).text != "{" && tokens.at(p).text != "*") {
          item.names.emplace_back("default", name());
          named = p < tokens.size() && tokens.at(p).text == ",";
          if (named) ++p;
        }
        if (named && !native && !reexport && p < tokens.size() && tokens.at(p).text == "*") {
          ++p; expect("as"); item.namespace_alias = name();
        } else if (named) {
          expect("{");
          do {
            if (c_import) {
              item.names.push_back(read_c_import_selection(tokens, p));
            } else {
              const auto original = name(!native);
              auto local = original;
              if (p < tokens.size() && tokens.at(p).text == "as") { ++p; local = name(reexport); }
              if (!reexport && local == "default") throw std::runtime_error("default import requires a local alias");
              item.names.emplace_back(original, local);
            }
            if (item.names.size() > 256) throw std::runtime_error("source import exceeds 256 names");
            if (p >= tokens.size() || tokens.at(p).text != ",") break;
            ++p;
            if (p < tokens.size() && tokens.at(p).text == "}") break;
          } while (true);
          expect("}");
        }
      }
      const bool local = reexport && !item.wildcard && (p >= tokens.size() || tokens.at(p).text != "from");
      if (!local) {
        expect("from");
        if (p >= tokens.size()) throw std::runtime_error("source import requires a path string");
        item.path = string_literal_value(tokens.at(p++).text);
        const bool package_name = !item.path.empty() &&
            item.path.find_first_not_of("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_-") == std::string::npos;
        if (!native && item.path.rfind("./", 0) != 0 && item.path.rfind("../", 0) != 0 && !standard_module_supported(item.path) && !package_name)
          throw std::runtime_error("source import requires a relative file path, package name or supported standard module");
        if (item.path.find('\0') != std::string::npos || item.path.find('\\') != std::string::npos || item.path.find(':') != std::string::npos)
          throw std::runtime_error("source import path contains unsupported bytes");
        if (native) item.path = native_library_key(tokens.at(i + 1).text, item.path);
      }
      if (p < tokens.size() && tokens.at(p).text == ";") ++p;
      else if (!implicit_terminator(tokens, p)) throw std::runtime_error("source import requires a terminator");
      if ((local || native) && ++clauses > 256) throw std::runtime_error("source module exceeds 256 local export/native import declarations");
      if (local) {
        auto& exports = item.type_only ? out.local_type_exports : out.local_exports;
        exports.insert(exports.end(), item.names.begin(), item.names.end());
      } else if (native) out.cpp_imports.push_back(std::move(item));
      else out.imports.push_back(std::move(item));
      i = p - 1; boundary = true;
      continue;
    }
    out.tokens.push_back(token);
    if (token.text == "(" || token.text == "[" || token.text == "{")
      closing.push_back(token.text == "(" ? ")" : token.text == "[" ? "]" : "}");
    else if (token.text == ")" || token.text == "]" || token.text == "}") {
      if (closing.empty() || closing.back() != token.text) throw std::runtime_error("unbalanced source module delimiters");
      closing.pop_back();
    }
    boundary = closing.empty() && (token.text == ";" || token.text == "}");
  }
  if (!closing.empty()) throw std::runtime_error("unbalanced source module delimiters");
  return out;
}

std::map<std::string, std::string> collect_cpp_type_imports(const std::vector<Token>& tokens,
                                                          const CPPTypeBindings& bindings) {
  std::map<std::string, std::string> result;
  if (bindings.empty()) return result;
  for (const auto& clause : extract_source_imports(tokens, 0, true).cpp_imports) {
    for (const auto& [name, alias] : clause.names) {
      const auto type = bindings.find({clause.path, name});
      if (type != bindings.end() && !result.emplace(alias, type->second).second)
        throw std::runtime_error("duplicate C++ type import: " + alias);
    }
  }
  return result;
}
}

// @spatial
// @initcheck
