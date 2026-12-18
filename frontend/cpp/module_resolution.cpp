// @koichiro
#include "module_resolution.hpp"
#include "module_constants.hpp"
#include "source_diagnostics.hpp"
#include "source_imports.hpp"
#include "terminators.hpp"
#include "class_static_constants.hpp"
#include <map>

namespace source_frontend {
namespace {
using Key = std::pair<bool, std::string>;
using Declarations = std::map<Key, std::vector<Token>>;
Declarations collect(const std::vector<Token>& tokens, std::set<std::string>& runtime_names) {
  Declarations result;
  std::size_t braces = 0;
  for (std::size_t i = 0; i < tokens.size(); ++i) {
    const auto& token = tokens.at(i);
    const bool boundary = i == 0 || token.line_break_before || tokens.at(i - 1).text == ";" || tokens.at(i - 1).text == "}" ||
        (token.text == "const" && tokens.at(i - 1).text == "export");
    const bool constant = token.text == "const" && i + 2 < tokens.size() && tokens.at(i + 2).text == ":";
    // A type extent is folded before functions are fully parsed. Preserve
    // callable names so a shadowed builtin cannot accidentally be evaluated.
    if (braces == 0 && i + 2 < tokens.size() &&
        (token.text == "function" || (token.text == "const" && tokens.at(i + 2).text == "=")))
      runtime_names.insert(tokens.at(i + 1).text);
    if (braces == 0 && native_import_at(tokens, i) && i + 2 < tokens.size() && tokens.at(i + 2).text == "{") {
      auto selection = i + 3;
      while (selection < tokens.size() && !tokens.at(selection).text.empty() && tokens.at(selection).text != "}") {
        auto name = tokens.at(selection++).text;
        if (selection + 1 < tokens.size() && tokens.at(selection).text == "as") {
          name = tokens.at(selection + 1).text; selection += 2;
        }
        runtime_names.insert(name);
        if (selection >= tokens.size() || tokens.at(selection).text != ",") break;
        ++selection;
      }
    }
    if (braces == 0 && boundary && (constant || token.text == "type")) {
      if (i + 2 >= tokens.size()) throw std::runtime_error("incomplete module declaration");
      const Key key{constant, tokens.at(i + 1).text};
      std::vector<Token> declaration;
      std::vector<std::string> closing;
      bool terminated = false;
      const auto start = i;
      for (; i < tokens.size(); ++i) {
        const auto& item = tokens.at(i);
        // Expressions may continue across newlines. Only the next module
        // declaration (or EOF) ends collection without an explicit separator;
        // the declaration's parser still validates completeness.
        const bool next_declaration = item.text == "type" || item.text == "const" ||
            item.text == "function" || item.text == "import" || item.text == "export" ||
            item.koichiro_target != std::string::npos;
        if (i > start && closing.empty() && implicit_terminator(tokens, i) &&
            (item.text.empty() || next_declaration)) {
          declaration.push_back(Token{"", item.offset});
          --i; terminated = true; break;
        }
        declaration.push_back(item);
        if (item.text == "(" || item.text == "[" || item.text == "{") {
          closing.push_back(item.text == "(" ? ")" : item.text == "[" ? "]" : "}");
        } else if (item.text == ")" || item.text == "]" || item.text == "}") {
          if (closing.empty() || closing.back() != item.text) throw std::runtime_error("unbalanced module declaration");
          closing.pop_back();
        } else if (item.text == ";" && closing.empty()) { terminated = true; break; }
      }
      if (!terminated) throw std::runtime_error("module declaration requires a terminator");
      if (!declaration.back().text.empty()) declaration.push_back(Token{"", declaration.back().offset});
      if (!result.emplace(key, std::move(declaration)).second) throw std::runtime_error("duplicate module declaration: " + key.second);
      continue;
    }
    if (token.text == "{") ++braces;
    else if (token.text == "}" && braces != 0) --braces;
  }
  return result;
}
}
AliasModule resolve_module_declarations(const std::vector<Token>& tokens, unsigned pointer_bits,
    const std::string& data_model, const std::function<Function(const AliasModule&)>& parse_constant,
    const std::set<std::string>& class_names, const std::set<std::string>& imported_names,
    const std::map<std::string, Expression>& imported_constants,
    const std::map<std::string, std::string>& imported_types, const SourceNamespaces& namespaces,
    const std::map<std::string, std::string>& declaration_scopes, const std::string& native_struct_scope) {
  std::set<std::string> runtime_names;
  const auto declarations = collect(tokens, runtime_names);
  for (const auto& name : imported_names) if (!imported_types.count(name)) runtime_names.insert(name);
  auto module = resolve_type_aliases({Token{"", 0}}, pointer_bits, data_model, imported_constants, {}, {}, imported_types, namespaces);
  module.native_struct_scope = native_struct_scope;
  module.class_names = class_names;
  module.class_qualifiers = class_qualifiers_from_tokens(tokens, class_names);
  module.runtime_names = std::move(runtime_names);
  checking::Signatures signatures;
  for (const auto& [name, value] : imported_constants)
    signatures.emplace(name, checking::Signature{{}, value.type, false, {}, true, value});
  for (const auto& [key, unused] : declarations) {
    (void)unused;
    if (imported_names.count(key.second))
      throw std::runtime_error("source import conflicts with declaration: " + key.second);
    if (key.first) signatures.emplace(key.second, checking::Signature{{}, "", false, {}, true, {}});
    else module.declared_types.insert(key.second);
  }
  // Imported/local callables shadow constant builtins too. Their bodies are
  // not executed by the constant evaluator, even when an alias spells len.
  for (const auto& name : module.runtime_names)
    signatures.emplace(name, checking::Signature{{}, "void", false, {}, false, {}});
  std::map<Key, unsigned> state;
  std::map<std::string, Function> parsed;
  std::map<std::string, std::vector<std::string>> references;
  for (const auto& [root, unused] : declarations) {
    (void)unused;
    if (state[root] == 2) continue;
    std::vector<Key> work{root};
    state[root] = 1;
    while (!work.empty()) {
      const auto key = work.back();
      const auto scope = declaration_scopes.find(key.second);
      const auto namespace_scope = scope == declaration_scopes.end() ? "" : scope->second;
      module.declaration_namespace = namespace_scope;
      try {
        if (!key.first) module.types[key.second] = resolve_alias_declaration(declarations.at(key), module, namespace_scope);
        else {
          if (!parsed.count(key.second)) {
            module.tokens = declarations.at(key);
            auto function = parse_constant(module);
            references[key.second] = module_constant_dependencies(function.constant_value, signatures);
            parsed.emplace(key.second, std::move(function));
          }
          for (const auto& dependency : references.at(key.second))
            if (!module.constants.count(dependency)) throw ModuleDependency(true, dependency);
          const auto& function = parsed.at(key.second);
          auto& signature = signatures.at(key.second);
          signature.result = function.result_type;
          signature.constant_value = check_module_constant_value(function, signatures);
          module.constants.emplace(key.second, signature.constant_value);
        }
        state[key] = 2;
        work.pop_back();
      } catch (const ModuleDependency& request) {
        const Key dependency{request.constant, request.name};
        if (!declarations.count(dependency)) throw std::runtime_error(request.what());
        if (state[dependency] == 1)
          throw std::runtime_error("cyclic module type/value dependency: " + key.second + " -> " + request.name);
        if (state[dependency] == 2) throw std::runtime_error("resolved module dependency unavailable: " + request.name);
        state[dependency] = 1;
        work.push_back(dependency);
      } catch (const SourceError&) {
        throw;
      } catch (const std::runtime_error& error) {
        if (key.first) throw SourceError(error.what(), declarations.at(key).front().offset);
        throw;
      }
    }
  }
  // Validate and strip all original alias declarations with concrete values.
  return resolve_type_aliases(tokens, pointer_bits, data_model, module.constants, module.runtime_names, class_names,
      imported_types, namespaces, declaration_scopes, native_struct_scope);
}
}

// @spatial
// @initcheck
