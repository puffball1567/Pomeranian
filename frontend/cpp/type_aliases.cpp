// @koichiro
#include "type_aliases.hpp"
#include "namespace_lookup.hpp"
#include "native_enums.hpp"
#include "scalar_types.hpp"
#include "owned_values.hpp"
#include "native_objects.hpp"
#include "native_class_templates.hpp"
#include "native_template_arguments.hpp"
#include "bounded_boxes.hpp"
#include "shared_boxes.hpp"
#include "tagged_unions.hpp"
#include "native_unions.hpp"
#include "native_structs.hpp"
#include "tasks.hpp"
#include "channels.hpp"
#include "shared_atomics.hpp"
#include "strings.hpp"
#include "safe_references.hpp"
#include "arrays.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "function_types.hpp"
#include "records.hpp"
#include "record_intersections.hpp"
#include "constant_extents.hpp"
#include "module_resolution.hpp"
#include "terminators.hpp"
#include "classes.hpp"
#include "class_static_constants.hpp"
#include "tuple_types.hpp"
#include <set>
#include <stdexcept>

namespace source_frontend {
namespace {
using AlignmentClauses = std::vector<std::vector<Token>>;

struct AliasDefinition {
  struct Part {
    std::string kind, text;
    std::size_t count = 0;
    std::vector<std::string> fields = {};
    std::vector<Token> extent = {};
    std::vector<NativeClassTemplateArgument> template_arguments = {};
    std::vector<AlignmentClauses> alignments = {};
  };
  std::vector<Part> parts;
  std::vector<std::string> dependencies;
};
bool alias_identifier(const std::string& name) {
  if (name == "defer" || name == "try" || name == "catch" || name == "throw" || name == "finally") return false;
  if (name.empty()) return false;
  const auto letter = [](char c) { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_'; };
  if (!letter(name.front())) return false;
  for (char c : name) if (!letter(c) && !(c >= '0' && c <= '9')) return false;
  const std::set<std::string> reserved = {"type", "function", "void", "return", "const", "let", "if", "else", "true", "false", "for", "while", "do", "switch", "case", "default", "break", "continue"};
  return name != "CppValue" && name != "Union" && name != "Channel" && name != "Task" && name != "interface" && name != "SharedBox" && name != "WeakBox" && name != "BoundedBox" && name != "CppEnum" && name != "CppUnscopedEnum" && name != "CppObject" && name != "Box" && name != "Ref" && name != "Array" && name != "Map" && name != "trap" && name != "null" && source_scalar_type(name).empty() && !reserved.count(name);
}
class AliasTypeParser {
  const std::vector<Token>& tokens;
  std::size_t& position;
  AliasDefinition& definition;
  std::string peek() const { return position < tokens.size() ? tokens.at(position).text : ""; }
  bool take(const std::string& token) {
    if (peek() != token) return false;
    ++position; return true;
  }
  void expect(const std::string& token) {
    if (!take(token)) throw std::runtime_error("expected '" + token + "' in type alias");
  }
  AlignmentClauses alignment_clauses() {
    AlignmentClauses clauses;
    while (peek() == "alignas" && (!tokens.at(position).line_break_before ||
        (position + 1 < tokens.size() && tokens.at(position + 1).text == "("))) {
      expect("alignas");
      expect("(");
      clauses.push_back(extent_tokens(tokens, position, ")", "alignas"));
    }
    return clauses;
  }
public:
  AliasTypeParser(const std::vector<Token>& input, std::size_t& cursor, AliasDefinition& output)
    : tokens(input), position(cursor), definition(output) {}
  void parse(unsigned depth = 0, bool allow_void = false) {
    postfix(depth, allow_void);
    unsigned operands = 1;
    while (take("&")) {
      if (++operands > 32) throw std::runtime_error("record intersection exceeds 32 operands");
      postfix(depth, false);
      definition.parts.push_back({"intersection", "", 0});
    }
  }
  void postfix(unsigned depth, bool allow_void) {
    primary(depth, allow_void);
    for (auto& member : native_member_suffixes(tokens, position))
      definition.parts.push_back({"native-member", std::move(member), 0});
    auto extents = fixed_array_suffixes(tokens, position);
    // T[A][B] has A rows of B elements. Materialize the inside type first.
    for (auto it = extents.rbegin(); it != extents.rend(); ++it)
      definition.parts.push_back({"array", "", 0, {}, std::move(*it)});
  }
  void primary(unsigned depth, bool allow_void) {
    if (depth > 32) throw std::runtime_error("type nesting limit exceeded");
    const bool native_union = peek() == "union" && position + 1 < tokens.size() &&
        (tokens.at(position + 1).text == "{" || tokens.at(position + 1).text == "alignas");
    const bool native_struct = peek() == "struct" && position + 1 < tokens.size() &&
        (tokens.at(position + 1).text == "{" || tokens.at(position + 1).text == "alignas");
    if (take("Atomic")) {
      expect("<"); parse(depth + 1); expect(">"); definition.parts.push_back({"atomic", "", 0});
    } else if (take("Union")) {
      expect("<"); parse(depth + 1); expect(","); parse(depth + 1); expect(">");
      definition.parts.push_back({"union", "", 0});
    } else if(take("Channel")) {
      expect("<"); parse(depth+1); expect(">"); definition.parts.push_back({"channel","",0});
    } else if (take("Task")) {
      expect("<"); parse(depth + 1); expect(">");
      definition.parts.push_back({"task", "", 0});
    } else if (take("SharedBox")) {
      expect("<"); parse(depth + 1); expect(">");
      definition.parts.push_back({"shared", "", 0});
    } else if (take("WeakBox")) {
      expect("<"); parse(depth + 1); expect(">");
      definition.parts.push_back({"weak", "", 0});
    } else if (take("BoundedBox")) {
      expect("<"); parse(depth + 1); expect(">");
      definition.parts.push_back({"bounded", "", 0});
    } else if (peek() == "CppEnum" || peek() == "CppUnscopedEnum") {
      const auto kind = peek();
      ++position;
      expect("<");const auto header=string_literal_value(peek());++position;
      expect(",");const auto symbol=string_literal_value(peek());++position;
      expect(","); parse(depth + 1); expect(">");
      definition.parts.push_back({"native-enum", kind, 0, {header, symbol}});
    } else if (take("CppObject")) {
      expect("<"); const auto header = string_literal_value(peek()); ++position;
      expect(","); const auto symbol = string_literal_value(peek()); ++position;
      if (take(",")) {
        expect("["); std::vector<NativeClassTemplateArgument> arguments;
        if (peek() != "]") do {
          if (arguments.size() == 16) throw std::runtime_error("native class template arguments exceed 16");
          auto& arg = arguments.emplace_back();
          if (take("CppValue")) {
            arg.kind = "constant"; expect("<"); parse(depth + 1);
            expect(","); arg.value = native_class_template_literal(tokens, position); expect(">");
          } else { arg.kind = "type"; parse(depth + 1); }
        } while (take(","));
        expect("]"); expect(">");
        definition.parts.push_back({"native-template", "", arguments.size(), {header, symbol}, {}, arguments});
      } else {
        expect(">"); definition.parts.push_back({"native-object", native_object_type(header, symbol), 0});
      }
    } else if (take("Ref")) {
      expect("<"); parse(depth + 1); expect(">");
      definition.parts.push_back({"reference", "", 0});
    } else if (take("Box")) {
      expect("<"); parse(depth + 1); expect(">");
      definition.parts.push_back({"owned", "", 0});
    } else if (take("Map")) {
      expect("<"); parse(depth + 1); expect(","); parse(depth + 1); expect(">");
      definition.parts.push_back({"map", "", 0});
    } else if (take("Array")) {
      expect("<"); parse(depth + 1); expect(">");
      definition.parts.push_back({"dynamic", "", 0});
    } else if (peek() == "{" || native_union || native_struct) {
      std::vector<AlignmentClauses> alignments;
      if (native_union) expect("union");
      if (native_struct) {
        if (depth != 0 || !definition.parts.empty()) throw std::runtime_error("native struct requires a named type declaration");
        expect("struct");
      }
      if (native_struct || native_union) alignments.push_back(alignment_clauses());
      expect("{");
      std::vector<std::string> fields;
      if (!take("}")) {
        do {
          const auto name = record_source_field(peek());
          ++position; expect(":"); parse(depth + 1); fields.push_back(name);
          if (native_struct || native_union) alignments.push_back(alignment_clauses());
          if (fields.size() > 64) throw std::runtime_error("record field limit exceeded");
          if (take("}")) break;
          if (!take(",") && !take(";") && !implicit_terminator(tokens, position))
            throw std::runtime_error("expected record member separator in type alias");
        } while (!take("}"));
      }
      const auto kind = native_union ? "native-union" : native_struct ? "native-struct" : "record";
      AliasDefinition::Part part{kind, "", fields.size(), std::move(fields)};
      part.alignments = std::move(alignments);
      definition.parts.push_back(std::move(part));
    } else if (peek() == "[" && tuple_type_ahead(tokens, position)) {
      expect("[");
      std::vector<std::string> fields;
      if (peek() != "]") do {
        if (fields.size() == 64) throw std::runtime_error("tuple element limit exceeded");
        parse(depth + 1);
        fields.push_back(tuple_field_name(fields.size()));
      } while (take(",") && peek() != "]");
      expect("]");
      definition.parts.push_back({"record", "", fields.size(), fields});
    } else if (take("[")) {
      const auto length = extent_tokens(tokens, position, "]"); parse(depth + 1);
      definition.parts.push_back({"array", "", 0, {}, length});
    } else if (take("(")) {
      if (peek() != ")" && (position + 1 >= tokens.size() || tokens.at(position + 1).text != ":")) {
        parse(depth + 1); expect(")"); return;
      }
      std::size_t count = 0;
      if (!take(")")) {
        do {
          if (!alias_identifier(peek())) throw std::runtime_error("expected function type parameter name");
          ++position; expect(":"); parse(depth + 1);
          if (++count > 64) throw std::runtime_error("function type parameter limit exceeded");
        } while (take(",") && peek() != ")");
        expect(")");
      }
      expect("=>"); parse(depth + 1, true);
      definition.parts.push_back({"function", "", count});
    } else {
      auto name = peek(); ++position;
      unsigned members = 1;
      while (take(".")) {
        if (++members > 33) throw std::runtime_error("source namespace path exceeds 32 members");
        if (peek() != "default" && !alias_identifier(peek())) throw std::runtime_error("invalid qualified type member");
        name += "." + peek(); ++position;
      }
      if (source_scalar_type(name).empty() && !(allow_void && name == "void")) {
        if (name.find('.') == std::string::npos && !alias_identifier(name)) throw std::runtime_error("invalid alias target: " + name);
        definition.dependencies.push_back(name);
      }
      definition.parts.push_back({"name", name, 0});
    }
  }
};
std::string materialize(const AliasDefinition& definition, const AliasModule& module,
    const std::string& namespace_scope, const std::string& name) {
  std::vector<std::string> values;
  for (const auto& part : definition.parts) {
    if (part.kind == "name") {
      auto type = source_scalar_type(part.text);
      if (type.empty() && part.text == "void") type = "void";
      if (type.empty()) type = module.types.at(namespace_member_name(part.text, module.namespaces, namespace_scope));
      values.push_back(type);
    } else if (part.kind == "intersection") {
      const auto right = values.back(); values.pop_back();
      values.back() = intersect_record_types(values.back(), right);
    } else if (part.kind == "atomic") {
      values.back() = shared_atomic_type(values.back());
    } else if (part.kind == "union") {
      const auto second = values.back(); values.pop_back();
      values.back() = tagged_union_type(values.back(), second);
    } else if(part.kind=="channel") {
      values.back()=channel_type(values.back());
    } else if (part.kind == "task") {
      values.back() = task_type(values.back());
    } else if (part.kind == "shared" || part.kind == "weak") {
      values.back() = shared_box_type(values.back(),part.kind == "weak");
    } else if (part.kind == "bounded") {
      values.back() = bounded_box_type(values.back());
    } else if (part.kind == "native-enum") {
      values.back() = native_enum_type(part.fields.at(0), part.fields.at(1), values.back(), part.text == "CppUnscopedEnum");
    } else if (part.kind == "native-object") {
      values.push_back(part.text);
    } else if (part.kind == "native-member") {
      values.back() = native_member_type(values.back(), part.text);
    } else if (part.kind == "native-template") {
      const auto first = values.size() - part.count;
      auto arguments = part.template_arguments;
      for (std::size_t i = 0; i < arguments.size(); ++i) arguments.at(i).type = values.at(first + i);
      const auto type = native_class_template_type(part.fields.at(0), part.fields.at(1), arguments);
      values.resize(first); values.push_back(type);
    } else if (part.kind == "map") {
      const auto value = values.back(); values.pop_back();
      values.back() = map_type(values.back(), value);
    } else if (part.kind == "owned") {
      values.back() = owned_value_type(values.back());
    } else if (part.kind == "reference") {
      values.back() = reference_type(values.back());
    } else if (part.kind == "dynamic") {
      values.back() = dynamic_array_type(values.back());
    } else if (part.kind == "array") {
      values.back() = array_type(constant_extent(part.extent, module, 1, namespace_scope), values.back());
    } else if (part.kind == "record" || part.kind == "native-union" || part.kind == "native-struct") {
      const auto first = values.size() - part.count;
      RecordFields fields;
      for (std::size_t i = 0; i < part.count; ++i) fields.emplace_back(part.fields.at(i), values.at(first + i));
      std::string type;
      if (part.kind == "native-struct" || part.kind == "native-union") {
        std::vector<std::string> alignments;
        for (const auto& clauses : part.alignments)
          alignments.push_back(constant_alignment(clauses, module, namespace_scope));
        type = part.kind == "native-struct" ? native_struct_type(module.native_struct_scope + name, fields, alignments)
                                           : native_union_type(fields, alignments);
      } else {
        type = record_type(fields);
      }
      values.resize(first); values.push_back(type);
    } else {
      const auto first = values.size() - part.count - 1;
      std::vector<std::string> parameters;
      for (std::size_t i = first; i + 1 < values.size(); ++i) parameters.push_back(values.at(i));
      const auto type = function_type(parameters, values.back());
      values.resize(first); values.push_back(type);
    }
  }
  return values.at(0);
}
}
bool source_alias_identifier(const std::string& name) { return alias_identifier(name); }
std::size_t alias_type_end(const std::vector<Token>& tokens, std::size_t start) {
  AliasDefinition definition;
  AliasTypeParser(tokens, start, definition).parse();
  return start;
}
std::string resolve_alias_declaration(const std::vector<Token>& tokens, const AliasModule& module,
                                      const std::string& namespace_scope) {
  if (tokens.size() < 5 || tokens.at(0).text != "type" || tokens.at(2).text != "=")
    throw std::runtime_error("expected type Name = Type;");
  AliasDefinition definition;
  std::size_t cursor = 3;
  AliasTypeParser(tokens, cursor, definition).parse();
  if (cursor < tokens.size() && tokens.at(cursor).text == ";") ++cursor;
  if (cursor + 1 != tokens.size() || !tokens.at(cursor).text.empty())
    throw std::runtime_error("invalid type alias declaration");
  for (const auto& dependency : definition.dependencies) {
    const auto name = namespace_member_name(dependency, module.namespaces, namespace_scope);
    if (!module.types.count(name)) throw ModuleDependency(false, name);
  }
  const auto type = materialize(definition, module, namespace_scope, tokens.at(1).text);
  return module.class_names.count(tokens.at(1).text) ? class_type(tokens.at(1).text, type) : type;
}
AliasModule resolve_type_aliases(const std::vector<Token>& tokens, unsigned pointer_bits, const std::string& data_model,
                                 const std::map<std::string, Expression>& constants,
                                 const std::set<std::string>& runtime_names, const std::set<std::string>& class_names,
                                 const std::map<std::string, std::string>& imported_types, const SourceNamespaces& namespaces,
                                 const std::map<std::string, std::string>& declaration_scopes, const std::string& native_struct_scope) {
  AliasModule module;
  module.namespaces = namespaces;
  module.native_struct_scope = native_struct_scope;
  for (const auto& [name, type] : imported_types) {
    if (!source_alias_identifier(name) || name == "isize" || name == "usize" || name == "uintptr" ||
        name == "c_int" || name == "c_uint" || name == "c_long" || name == "c_ulong")
      throw std::runtime_error("reserved or invalid imported type name: " + name);
    module.types.emplace(name, type);
  }
  module.constants = constants;
  module.runtime_names = runtime_names;
  module.class_names = class_names;
  module.class_qualifiers = class_qualifiers_from_tokens(tokens, class_names);
  if (!data_model.empty()) {
    if (data_model != "ilp32" && data_model != "lp64" && data_model != "llp64") throw std::runtime_error("unsupported C++ data model");
    if (pointer_bits != (data_model == "ilp32" ? 32u : 64u)) throw std::runtime_error("data model and pointer width disagree");
    module.types.emplace("c_int", "i32");
    module.types.emplace("c_uint", "u32");
    module.types.emplace("c_long", data_model == "lp64" ? "i64" : "i32");
    module.types.emplace("c_ulong", data_model == "lp64" ? "u64" : "u32");
  }
  if (pointer_bits != 0 && pointer_bits != 32 && pointer_bits != 64) throw std::runtime_error("pointer width must be 32 or 64");
  if (pointer_bits != 0) {
    module.types.emplace("isize", "i" + std::to_string(pointer_bits));
    module.types.emplace("usize", "u" + std::to_string(pointer_bits));
    module.types.emplace("uintptr", "u" + std::to_string(pointer_bits));
  }
  std::map<std::string, AliasDefinition> declarations;
  std::size_t braces = 0;
  for (std::size_t i = 0; i < tokens.size(); ++i) {
    const auto& token = tokens.at(i);
    const bool boundary = i == 0 || token.line_break_before || tokens.at(i - 1).text == ";" || tokens.at(i - 1).text == "}";
    if (braces == 0 && boundary && token.text == "type") {
      if (i + 3 >= tokens.size() || tokens.at(i + 2).text != "=")
        throw std::runtime_error("expected type Name = Type;");
      const auto name = tokens.at(i + 1).text;
      if (imported_types.count(name) || namespaces.count(name)) throw std::runtime_error("source import conflicts with type: " + name);
      if (name == "isize" || name == "usize" || name == "uintptr") throw std::runtime_error("reserved pointer-width type name");
      if (name == "c_int" || name == "c_uint" || name == "c_long" || name == "c_ulong") throw std::runtime_error("reserved data-model type name");
      if (!alias_identifier(name)) throw std::runtime_error("invalid type alias name: " + name);
      AliasDefinition definition;
      auto end = i + 3;
      AliasTypeParser(tokens, end, definition).parse();
      if (end >= tokens.size() || (tokens.at(end).text != ";" && !implicit_terminator(tokens, end)))
        throw std::runtime_error("expected type alias terminator");
      if (!declarations.emplace(name, definition).second) throw std::runtime_error("duplicate type alias: " + name);
      i = tokens.at(end).text == ";" ? end : end - 1; continue;
    }
    if (token.text == "{") ++braces;
    else if (token.text == "}" && braces != 0) --braces;
    module.tokens.push_back(token);
  }
  for (const auto& declaration : declarations) module.declared_types.insert(declaration.first);
  for (const auto& declaration : declarations) {
    // Iterative dependency traversal handles long chains and branching signatures
    // without consuming the call stack; visiting nodes detect recursive aliases.
    std::set<std::string> visiting;
    std::vector<std::pair<std::string, std::size_t>> work{{declaration.first, 0}};
    while (!work.empty()) {
      const auto name = work.back().first;
      if (module.types.count(name)) { work.pop_back(); continue; }
      const auto found = declarations.find(name);
      if (found == declarations.end()) throw std::runtime_error("unknown alias target: " + name);
      visiting.insert(name);
      const auto scope = declaration_scopes.find(name);
      const auto namespace_scope = scope == declaration_scopes.end() ? "" : scope->second;
      const auto& dependencies = found->second.dependencies;
      auto& index = work.back().second;
      if (index < dependencies.size()) {
        const auto dependency = namespace_member_name(dependencies.at(index++), module.namespaces, namespace_scope);
        if (visiting.count(dependency)) throw std::runtime_error("cyclic type alias: " + dependency);
        if (!module.types.count(dependency)) work.emplace_back(dependency, 0);
      } else {
        try {
          const auto type = materialize(found->second, module, namespace_scope, name);
          module.types.emplace(name, class_names.count(name) ? class_type(name, type) : type);
          visiting.erase(name); work.pop_back();
        } catch (const ModuleDependency& request) {
          // Extent expressions may introduce type dependencies through a
          // conversion such as [Count(3)]T, in addition to ordinary leaf types.
          if (request.constant) throw;
          if (visiting.count(request.name)) throw std::runtime_error("cyclic type alias: " + request.name);
          if (!declarations.count(request.name)) throw std::runtime_error(request.what());
          work.emplace_back(request.name, 0);
        }
      }
    }
  }
  return module;
}
}

// @spatial
// @initcheck
