// @koichiro
#include "source_modules.hpp"
#include "library_exports.hpp"
#include "source_diagnostics.hpp"
#include "source_imports.hpp"
#include "source_default_exports.hpp"
#include "source_namespace_exports.hpp"
#include "source_overloads.hpp"
#include "source_exports.hpp"
#include "source_type_exports.hpp"
#include "source_wildcard_exports.hpp"
#include "source_stdlib.hpp"
#include <array>
#include <filesystem>
#include <fstream>
#include <stdexcept>

namespace source_frontend {
namespace {
namespace fs = std::filesystem;
constexpr std::size_t file_limit = 1024 * 1024, graph_limit = 4 * file_limit;
struct Module {
  fs::path path;
  ParsedSource syntax;
  unsigned state = 0;
  std::map<std::string, std::string> globals, exports;
  std::string display_name;
};
struct ModuleImports {
  std::map<std::string, std::string> values, types, forwarded_values, forwarded_types;
  std::map<std::string, std::string> type_origins, forwarded_type_origins;
  std::map<std::string, Expression> constants, forwarded_constants;
  std::map<std::string, std::string> namespace_symbols;
  SourceWildcardExports wildcard;
  SourceNamespaces namespaces;
  std::set<std::string> used_names;
};
bool within(const fs::path& root, const fs::path& path) {
  auto a = root.begin(), b = path.begin();
  for (; a != root.end(); ++a, ++b) if (b == path.end() || *a != *b) return false;
  return true;
}
void resolve_statement_locations(std::vector<Statement>& statements, const SourceLines& lines) {
  for (auto& statement : statements) {
    lines.resolve(statement.source_location);
    resolve_statement_locations(statement.body, lines);
    resolve_statement_locations(statement.alternative, lines);
    for (auto& branch : statement.cases) resolve_statement_locations(branch.body, lines);
  }
}
void resolve_source_locations(std::vector<Function>& functions, const std::string& file, std::string_view text) {
  const SourceLines lines(text);
  for (auto& function : functions) {
    if (!function.foreign_cpp.empty()) continue;
    function.source_file = file;
    function.source_name = function.function_overload_name.empty() ? function.name : function.function_overload_name;
    lines.resolve(function.source_location);
    resolve_statement_locations(function.body, lines);
  }
}
class Loader {
  fs::path root;
  unsigned pointer_bits;
  const std::string& data_model;
  const CPPBindings& bindings;
  const SourcePackages& packages;
  bool scan_native;
  bool source_locations;
  std::set<std::pair<std::string, std::string>> native_imports;
  std::vector<Module> modules;
  std::map<std::pair<fs::path, std::string>, std::size_t> identities;
  std::size_t bytes = 0, functions = 0;
  std::vector<std::size_t> stack;
  SourceNamespaceViews namespace_views;
  std::string label(std::size_t index) const {
    const auto& module = modules.at(index);
    if (!module.display_name.empty()) return module.display_name;
    return module.path.lexically_relative(root).generic_string();
  }
  fs::path resolve(const fs::path& path, const fs::path& boundary) const {
    std::error_code error;
    const auto canonical = fs::canonical(path, error);
    if (error) throw std::runtime_error("cannot resolve source file");
    if (!within(boundary, canonical)) throw std::runtime_error("source file escapes module root");
    if (!fs::is_regular_file(canonical, error) || error) throw std::runtime_error("source path is not a regular file");
    return canonical;
  }
  std::string read(const fs::path& path) {
    std::ifstream input(path, std::ios::binary);
    if (!input) throw std::runtime_error("cannot open source file");
    std::array<char, 8192> buffer{};
    std::string source;
    while (input) {
      input.read(buffer.data(), static_cast<std::streamsize>(buffer.size()));
      const auto count = static_cast<std::size_t>(input.gcount());
      if (count > file_limit - source.size()) throw std::runtime_error("source exceeds 1 MiB limit");
      if (count > graph_limit - bytes) throw std::runtime_error("source graph exceeds 4 MiB limit");
      source.append(buffer.data(), count); bytes += count;
    }
    if (input.bad()) throw std::runtime_error("source file read failed");
    return source;
  }
  void import_leaf(const std::pair<std::string, std::string>& selection,
      const std::map<std::string, std::string>& values, const std::map<std::string, Expression>& constants,
      const SourceTypeExports& exported_types, bool reexport, bool type_only, ModuleImports& resolved) {
    const auto type = exported_types.types.find(selection.first);
    if (type != exported_types.types.end()) {
      auto& types = reexport ? resolved.forwarded_types : resolved.types;
      if ((reexport && resolved.forwarded_values.count(selection.second)) || !types.emplace(selection.second, type->second).second)
        throw std::runtime_error("duplicate source type binding: " + selection.second);
      auto& origins = reexport ? resolved.forwarded_type_origins : resolved.type_origins;
      origins.emplace(selection.second, exported_types.origins.at(selection.first));
      return;
    }
    const auto target = values.find(selection.first);
    if (target != values.end() && namespace_views.contains(target->second)) {
      const auto identity = type_only ? namespace_views.types_only(target->second) : target->second;
      if (!reexport) { import_namespace(selection.second, identity, false, resolved); return; }
      if (resolved.forwarded_types.count(selection.second) || !resolved.forwarded_values.emplace(selection.second, identity).second)
        throw std::runtime_error("duplicate source re-export: " + selection.second);
      return;
    }
    if (type_only) throw std::runtime_error("source type is not exported: " + selection.first);
    if (target == values.end()) throw std::runtime_error("source function or constant is not exported: " + selection.first);
    auto& published = reexport ? resolved.forwarded_values : resolved.values;
    if ((reexport && resolved.forwarded_types.count(selection.second)) || !published.emplace(selection.second, target->second).second)
      throw std::runtime_error(std::string(reexport ? "duplicate source re-export: " : "duplicate source import binding: ") + selection.second);
    const auto value = constants.find(selection.first);
    if (value != constants.end()) {
      auto& output = reexport ? resolved.forwarded_constants : resolved.constants;
      output.emplace(selection.second, value->second);
    }
  }
  void import_namespace(const std::string& root_name, const std::string& original,
      bool type_only, ModuleImports& resolved) {
    const auto identity = type_only ? namespace_views.types_only(original) : original;
    if (!resolved.namespace_symbols.emplace(root_name, identity).second)
      throw std::runtime_error("duplicate source namespace: " + root_name);
    const auto& view = namespace_views.at(identity);
    const auto members = bind_source_namespace(root_name, view.values, view.types.types,
        false, resolved.used_names, resolved.namespaces);
    for (const auto& member : members) import_leaf(member, view.values, view.constants, view.types, false, false, resolved);
  }
  std::size_t visit_import(const fs::path& path, const fs::path& boundary,
      const std::string& scope, const std::string& name) {
    if (name.rfind("std/", 0) == 0) return visit_standard(name);
    if (name.rfind("./", 0) == 0 || name.rfind("../", 0) == 0)
      return visit(path.parent_path() / fs::path(name), boundary, scope);
    const auto package = packages.find({scope, name});
    if (package == packages.end()) throw std::runtime_error("source package is not installed: " + name);
    return visit(package->second.entry, package->second.root, package->second.scope);
  }
  void import_dependencies(const fs::path& path, const fs::path& boundary, const std::string& scope,
      const std::vector<SourceImport>& imports, ModuleImports& resolved) {
    // Visits may reallocate modules. Only indices survive recursive loading.
    for (const auto& import : imports) {
      const auto dependency = visit_import(path, boundary, scope, import.path);
      const auto& selected = modules.at(dependency);
      if (import.wildcard) {
        if (!import.namespace_alias.empty()) {
          auto identity = namespace_views.define(dependency, selected.exports, selected.syntax.constant_exports, selected.syntax.type_exports);
          if (import.type_only) identity = namespace_views.types_only(identity);
          if (resolved.forwarded_types.count(import.namespace_alias) || !resolved.forwarded_values.emplace(import.namespace_alias, identity).second)
            throw std::runtime_error("duplicate source namespace export: " + import.namespace_alias);
        } else if (import.type_only) {
          std::map<std::string, std::string> namespaces;
          for (const auto& [name, target] : selected.exports)
            if (namespace_views.contains(target)) namespaces.emplace(name, namespace_views.types_only(target));
          collect_wildcard_source_exports(namespaces, {}, selected.syntax.type_exports, false, resolved.wildcard);
        } else collect_wildcard_source_exports(selected.exports, selected.syntax.constant_exports,
                                               selected.syntax.type_exports, false, resolved.wildcard);
        continue;
      }
      if (!import.namespace_alias.empty()) {
        const auto identity = namespace_views.define(dependency, selected.exports, selected.syntax.constant_exports, selected.syntax.type_exports);
        import_namespace(import.namespace_alias, identity, import.type_only, resolved);
      }
      for (const auto& selection : import.names)
        import_leaf(selection, selected.exports, selected.syntax.constant_exports, selected.syntax.type_exports, import.reexport, import.type_only, resolved);
    }
  }
  std::size_t visit(const fs::path& requested, const fs::path& boundary, const std::string& scope) {
    const auto path = resolve(requested, boundary);
    const auto identity = std::pair{path, scope};
    const auto found = identities.find(identity);
    if (found != identities.end()) {
      if (modules.at(found->second).state == 1) {
        std::string message = "cyclic source import: ";
        for (const auto id : stack) message += label(id) + " -> ";
        throw std::runtime_error(message + label(found->second));
      }
      return found->second;
    }
    if (stack.size() == 32) throw std::runtime_error("source import depth exceeds 32");
    const auto index = modules.size();
    identities.emplace(identity, index);
    modules.push_back(Module{}); modules.at(index).path = path; modules.at(index).state = 1;
    stack.push_back(index);
    const auto source = read(path);
    std::vector<Token> tokens;
    try {
      tokens = lex(source);
    } catch (const SourceError& error) {
      throw error.located(path.string(), source);
    }
    const auto default_export = extract_source_default_export(tokens);
    const auto extracted = extract_source_imports(default_export.tokens, default_export.local.empty() ? 0 : 1, scan_native);
    if (scan_native) {
      for (const auto& request : extracted.cpp_imports)
        for (const auto& selection : request.names) native_imports.emplace(request.path, selection.first);
      for (const auto& dependency : extracted.imports) visit_import(path, boundary, scope, dependency.path);
      modules.at(index).state = 2;
      stack.pop_back();
      return index;
    }
    std::set<std::string> names;
    for (const auto& import : extracted.imports) if (!import.reexport) for (const auto& selection : import.names)
      if (!names.insert(selection.second).second) throw std::runtime_error("duplicate source import binding: " + selection.second);
    for (const auto& import : extracted.imports) if (!import.reexport && !import.namespace_alias.empty())
      if (!names.insert(import.namespace_alias).second) throw std::runtime_error("duplicate source import binding: " + import.namespace_alias);
    ModuleImports imported;
    for (const auto& token : default_export.tokens) imported.used_names.insert(token.text);
    import_dependencies(path, boundary, scope, extracted.imports, imported);
    for (const auto& entry : imported.values) names.insert(entry.first);
    for (const auto& entry : imported.types) names.insert(entry.first);
    auto local_export_names = extracted.type_exports;
    if (!default_export.local.empty()) local_export_names.insert(default_export.local);
    for (const auto& selection : extracted.local_exports) local_export_names.insert(selection.first);
    for (const auto& selection : extracted.local_type_exports) local_export_names.insert(selection.first);
    const auto native_struct_scope = index == 0 ? "" : "m" + std::to_string(index) + "/";
    ParsedSource parsed;
    try {
      parsed = parse_source(extracted.tokens, pointer_bits, data_model, bindings, names,
                           imported.constants, local_export_names, imported.types, imported.namespaces, native_struct_scope);
    } catch (const SourceError& error) {
      throw error.located(path.string(), source);
    }
    if (source_locations) resolve_source_locations(parsed.functions, path.string(), source);
    imported.type_origins.merge(parsed.cpp_type_origins);
    const auto declaration_count = parsed.functions.size() + parsed.declared_types.size();
    if (declaration_count > 4096 - functions) throw std::runtime_error("source graph exceeds 4096 declarations");
    functions += declaration_count;
    const auto overloads = source_overload_groups(parsed.functions);
    for (const auto& name : names) if (parsed.declared_types.count(name))
      throw std::runtime_error("source import conflicts with type: " + name);
    auto& module = modules.at(index);
    std::map<std::string, std::size_t> declarations;
    const auto prefix = index == 0 ? "" : "$module_" + std::to_string(index) + "_";
    const auto type_origin_prefix = "$type_module_" + std::to_string(index) + "_";
    for (auto& fn : parsed.functions) {
      ++declarations[fn.name];
      if (names.count(fn.name)) throw std::runtime_error("source import conflicts with declaration: " + fn.name);
      if (index != 0 && (fn.class_member || fn.class_constructor || fn.name.rfind("$class_", 0) == 0))
        throw std::runtime_error("dependency value classes are not supported yet");
      if (fn.value_method && fn.c_export)
        throw std::runtime_error("extension C ABI exports require an ordinary entry wrapper");
      const auto target = prefix + fn.name;
      module.globals.emplace(fn.name, target);
      if (fn.public_export) {
        // Validate the C declaration before lowering the dependency's
        // exported source name to an internal symbol.
        if (index != 0 && fn.c_export) check_c_abi_export(fn);
        const auto published = module.exports.emplace(fn.name, target);
        if (!published.second && (!overloads.count(fn.name) || published.first->second != target))
          throw std::runtime_error("ambiguous source export: " + fn.name);
      }
      // Constants, generic declarations and overload groups publish source
      // names. Native interfaces use explicit concrete wrappers.
      if (index != 0 || fn.global_constant || fn.value_method || !fn.type_parameters.empty() || overloads.count(fn.name))
        fn.public_export = fn.c_export = false;
      fn.source_module = "module" + std::to_string(index);
    }
    for (const auto& [name, target] : module.exports) {
      (void)target;
      if (declarations.at(name) != 1 && !overloads.count(name)) throw std::runtime_error("ambiguous source export: " + name);
    }
    for (const auto& name : extracted.type_exports) {
      if (!parsed.declared_types.count(name)) throw std::runtime_error("source type export requires a declared alias: " + name);
      publish_source_type(name, parsed.source_types.at(name), type_origin_prefix + name, module.exports, parsed.type_exports);
    }
    // Re-exports forward the defining declaration; they create neither local
    // bindings nor native wrappers, and may coexist with private local names.
    for (const auto& [name, target] : imported.forwarded_values)
      if (parsed.type_exports.types.count(name) || !module.exports.emplace(name, target).second)
        throw std::runtime_error("conflicting source re-export: " + name);
    for (const auto& [name, type] : imported.forwarded_types)
      publish_source_type(name, type, imported.forwarded_type_origins.at(name), module.exports, parsed.type_exports);
    parsed.constant_exports.insert(imported.forwarded_constants.begin(), imported.forwarded_constants.end());
    for (const auto& [name, target] : imported.values) {
      if (!module.globals.emplace(name, target).second)
        throw std::runtime_error("duplicate source import binding: " + name);
      for (auto& fn : parsed.functions) fn.source_imports.insert(target);
    }
    for (const auto& [name, identity] : imported.namespace_symbols)
      if (!module.globals.emplace(name, identity).second)
        throw std::runtime_error("duplicate source namespace binding: " + name);
    publish_local_source_exports(extracted.local_exports, parsed, module.globals, declarations,
                                 module.exports, parsed.constant_exports, parsed.type_exports, imported.type_origins, type_origin_prefix, false, overloads);
    for (const auto& [local, published] : extracted.local_type_exports) {
      const auto ns = imported.namespace_symbols.find(local);
      if (ns == imported.namespace_symbols.end())
        publish_local_source_type(local, published, parsed, imported.type_origins, type_origin_prefix, module.exports, parsed.type_exports);
      else if (parsed.type_exports.types.count(published) || !module.exports.emplace(published, namespace_views.types_only(ns->second)).second)
        throw std::runtime_error("duplicate source namespace export: " + published);
    }
    if (!default_export.local.empty())
      publish_local_source_exports({{default_export.local, "default"}}, parsed, module.globals, declarations,
                                   module.exports, parsed.constant_exports, parsed.type_exports, imported.type_origins, type_origin_prefix, true, overloads);
    publish_wildcard_source_exports(imported.wildcard, module.exports, parsed.constant_exports, parsed.type_exports);
    parsed.local_export_constants.clear();
    parsed.source_types.clear();
    module.syntax = std::move(parsed);
    modules.at(index).state = 2; stack.pop_back();
    return index;
  }
  std::size_t visit_standard(const std::string& name) {
    const auto path = fs::path("@hakuryu-stdlib") / name;
    const auto identity = std::pair{path, std::string{}};
    const auto found = identities.find(identity);
    if (found != identities.end()) return found->second;
    if (stack.size() == 32) throw std::runtime_error("source import depth exceeds 32");
    const auto index = modules.size();
    identities.emplace(identity, index);
    modules.push_back(Module{});
    modules.at(index).path = path;
    modules.at(index).display_name = name;
    modules.at(index).state = 1;
    stack.push_back(index);
    const auto default_export = extract_source_default_export(lex(standard_module_source(name)));
    const auto extracted = extract_source_imports(default_export.tokens, default_export.local.empty() ? 0 : 1);
    if (!default_export.local.empty() || !extracted.imports.empty() || !extracted.local_exports.empty() || !extracted.local_type_exports.empty() || !extracted.type_exports.empty())
      throw std::runtime_error("standard source modules cannot import dependencies or use export clauses yet");
    auto parsed = parse_source(extracted.tokens, pointer_bits, data_model, bindings);
    const auto declaration_count = parsed.functions.size() + parsed.declared_types.size();
    if (declaration_count > 4096 - functions) throw std::runtime_error("source graph exceeds 4096 declarations");
    functions += declaration_count;
    auto& module = modules.at(index);
    std::map<std::string, std::size_t> declarations;
    const auto prefix = "$stdlib_" + name.substr(4) + "_";
    for (auto& fn : parsed.functions) {
      ++declarations[fn.name];
      const auto target = prefix + fn.name;
      module.globals.emplace(fn.name, target);
      if (fn.public_export && !module.exports.emplace(fn.name, target).second)
        throw std::runtime_error("ambiguous standard source export: " + fn.name);
      fn.public_export = fn.c_export = false;
      fn.source_module = "module" + std::to_string(index);
    }
    for (const auto& [export_name, target] : module.exports) {
      (void)target;
      if (declarations.at(export_name) != 1) throw std::runtime_error("ambiguous standard source export: " + export_name);
    }
    module.syntax = std::move(parsed);
    module.state = 2;
    stack.pop_back();
    return index;
  }
public:
  Loader(const fs::path& entry, const std::string& root_path, unsigned width,
      const std::string& model, const CPPBindings& native, const SourcePackages& installed,
      bool scan = false, bool locations = false)
    : pointer_bits(width), data_model(model), bindings(native), packages(installed), scan_native(scan),
      source_locations(locations) {
    std::error_code error;
    const auto canonical_entry = fs::canonical(entry, error);
    if (error) throw std::runtime_error("cannot resolve entry source file");
    root = root_path.empty() ? canonical_entry.parent_path() : fs::canonical(fs::path(root_path), error);
    if (error || !fs::is_directory(root, error) || error) throw std::runtime_error("invalid module root directory");
  }
  std::vector<Function> load(const fs::path& entry) {
    visit(entry, root, "");
    std::vector<Function> output;
    for (auto& module : modules) {
      bind_source_module(module.syntax.functions, module.globals);
      for (auto& fn : module.syntax.functions) output.push_back(std::move(fn));
    }
    return output;
  }
  std::string dependencies(const fs::path& entry) {
    visit(entry, root, "");
    std::string output;
    for (const auto& module : modules) {
      // A NUL delimiter preserves paths containing whitespace or newlines.
      output += module.display_name.empty() ? 'f' : 's';
      output += module.display_name.empty() ? module.path.generic_string() : module.display_name;
      output += '\0';
    }
    return output;
  }
  std::string cpp_imports(const fs::path& entry) {
    visit(entry, root, "");
    std::string output;
    for (const auto& [library, name] : native_imports) {
      output += library; output += '\0';
      output += name; output += '\0';
    }
    return output;
  }
};
}
std::vector<Function> load_source_modules(const std::string& entry_path,
    const std::string& root_path, unsigned pointer_bits, const std::string& data_model,
    const CPPBindings& bindings, const SourcePackages& packages, bool source_locations) {
  return Loader(fs::path(entry_path), root_path, pointer_bits, data_model, bindings, packages,
                false, source_locations).load(fs::path(entry_path));
}
std::string source_dependencies(const std::string& entry_path,
    const std::string& root_path, const CPPBindings& bindings, const SourcePackages& packages) {
  const std::string data_model;
  const fs::path entry(entry_path);
  return Loader(entry, root_path, 0, data_model, bindings, packages).dependencies(entry);
}
std::string source_cpp_imports(const std::string& entry_path,
    const std::string& root_path, const SourcePackages& packages) {
  const std::string model;
  const fs::path entry(entry_path);
  return Loader(entry, root_path, 0, model, {}, packages, true).cpp_imports(entry);
}
}

// @spatial
// @initcheck
