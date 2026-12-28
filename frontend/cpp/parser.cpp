// @koichiro
#include "syntax.hpp"
#include "integer_literals.hpp"
#include "source_diagnostics.hpp"
#include "local_aliases.hpp"
#include "native_enums.hpp"
#include "generic_reference_syntax.hpp"
#include "class_generic_methods.hpp"
#include "call_expressions.hpp"
#include "call_statement_lower.hpp"
#include "strings.hpp"
#include "native_unions.hpp"
#include "native_structs.hpp"
#include "operators.hpp"
#include "scalar_types.hpp"
#include "owned_values.hpp"
#include "native_objects.hpp"
#include "native_class_templates.hpp"
#include "native_template_arguments.hpp"
#include "bounded_boxes.hpp"
#include "shared_boxes.hpp"
#include "tagged_unions.hpp"
#include "tasks.hpp"
#include "channels.hpp"
#include "shared_atomics.hpp"
#include "safe_references.hpp"
#include "dynamic_arrays.hpp"
#include "maps.hpp"
#include "floating_point.hpp"
#include "complex_values.hpp"
#include "type_aliases.hpp"
#include "local_type_aliases.hpp"
#include "constant_extents.hpp"
#include "module_constants.hpp"
#include "module_resolution.hpp"
#include "source_imports.hpp"
#include "source_modules.hpp"
#include "namespace_declarations.hpp"
#include "namespace_lookup.hpp"
#include "namespace_aliases.hpp"
#include "template_literals.hpp"
#include "arrays.hpp"
#include "function_types.hpp"
#include "local_arrows.hpp"
#include "generic_arrows.hpp"
#include "generic_types.hpp"
#include "records.hpp"
#include "tuple_types.hpp"
#include "record_intersections.hpp"
#include "value_writes.hpp"
#include "terminators.hpp"
#include "classes.hpp"
#include "class_inheritance.hpp"
#include "interfaces.hpp"
#include "class_static_methods.hpp"
#include "class_setters.hpp"
#include "class_static_setters.hpp"
#include "source_koichiro.hpp"
#include <charconv>
#include <cstdint>
#include <limits>
#include <stdexcept>

namespace source_frontend {
namespace {
std::string native_alias_mode(const std::string& name) {
  if (name == "CppRef") return "lvalue";
  if (name == "CppRRef") return "rvalue";
  if (name == "CppPtr") return "pointer";
  if (name == "CArrayRRef") return "c-array-rvalue";
  if (name == "CArrayRef") return "c-array-ref";
  if (name == "CArrayPtr") return "c-array-pointer";
  return {};
}

class Parser {
  const AliasModule& module;
  const std::vector<Token>& tokens;
  const std::map<std::string, std::string>& aliases;
  const std::set<std::string>& declared_types;
  LocalTypeAliases local_types;
  const CPPBindings& foreign_bindings;
  std::set<std::string> active_type_parameters;
  std::vector<std::string> active_type_parameter_order;
  std::map<std::string, std::string> active_type_parameter_constraints;
  std::size_t import_count = 0;
  bool block_requires_koichiro = false;
  // Set while reading the generated binding prelude, the only input that may
  // name a C native struct descriptor directly.
  bool binding_prelude = false;
  bool block_box_raii = false;
  std::set<std::string> block_koichiro_checks;
  unsigned extent_depth;
  std::string active_namespace;
  std::map<std::string, std::string> active_namespace_members;
  std::string quoted_text() {
    const auto value = string_literal_value(peek()); ++position; return value;
  }
  void cpp_import(std::vector<Function>& functions, bool require_koichiro,
                  const CPPImportAnnotations& annotations) {
    const std::string language = take("c") ? "c" : "cpp";
    if (language == "cpp") expect("cpp");
    expect("{");
    std::vector<std::pair<std::string,std::string>> selections;
    do {
      if (selections.size() == 256) fail("C++ import exceeds 256 names");
      if (language == "c") {
        selections.push_back(read_c_import_selection(tokens, position));
      } else {
        const auto name = identifier(true);
        const auto alias = take("as") ? identifier(true) : name;
        selections.emplace_back(name, alias);
      }
    } while (take(",") && peek() != "}");
    expect("}"); expect("from");
    const auto library = native_library_key(language, quoted_text()); terminator();
    if (language == "c" && (require_koichiro || annotations.any()))
      fail("C imports take their contracts from cHeaders, not source annotations");
    if ((!annotations.list.first.empty() || !annotations.drains.empty()) &&
        (annotations.list.first.empty() || annotations.drains.empty() || selections.size() != 1))
      fail("@list and @drains require one annotated C++ import together");
    if (annotations.has_locks() && selections.size() != 1)
      fail("Koichiro lock annotations require one C++ import selection");
    if (annotations.has_jump() && (selections.size() != 1 || annotations.jumping_helper.empty() ||
        annotations.jumping_helper != annotations.jump_target.first))
      fail("@longjmps and @longjmps_to must name the same helper on one C++ import");
    if (!annotations.realloc.first.empty() && selections.size() != 1)
      fail("@realloc requires one C++ import selection");
    if (!annotations.distinct.empty() && selections.size() != 1)
      fail("@distinct requires one C++ import selection");
    if (!annotations.refcounted.type.empty() && selections.size() != 1)
      fail("@refcounted requires one C++ import selection");
    if (!annotations.unsafe_release.empty() && selections.size() != 1)
      fail("@unsafe requires one reviewed C++ import selection");
    for (const auto& selection : selections) {
      if (++import_count > 256) fail("C++ import exceeds 256 declarations");
      if (foreign_bindings.types.count({library, selection.first})) {
        if (require_koichiro || annotations.any())
          fail("C++ type imports cannot carry function contract annotations");
        continue;
      }
      if (!scalar_name(selection.second).empty())
        fail("C++ function import conflicts with a type name");
      bool found = false;
      for (const auto& binding : foreign_bindings.functions) {
        if (binding.foreign_library != library || binding.foreign_name != selection.first) continue;
        if (found) fail("ambiguous C++ binding");
        auto function = binding; function.name = selection.second;
        function.require_koichiro = require_koichiro || annotations.any();
        function.cpp_annotations = annotations;
        functions.push_back(std::move(function)); found = true;
      }
      if (!found) fail("missing C++ binding: " + library + "/" + selection.first);
    }
  }
  std::string scalar_name(const std::string& name) const {
    const auto resolved = module.lexical_type_names.count(name) ? name : namespace_member_name(name, module.namespaces, active_namespace);
    const auto found = aliases.find(resolved);
    if (found == aliases.end() && declared_types.count(resolved)) throw ModuleDependency(false, resolved);
    return found == aliases.end() ? source_scalar_type(name) : found->second;
  }
  std::string type_name(const std::string& name) const {
    if (local_types.contains(name)) return local_types.resolve(name);
    return scalar_name(name);
  }
  std::string scoped_extent(const std::vector<Token>& length) const {
    if (local_types.mentions(length) || !active_namespace.empty()) {
      auto environment = local_types.overlay(module);
      return constant_extent(length, environment, extent_depth + 1, active_namespace);
    }
    return constant_extent(length, module, extent_depth + 1);
  }
  std::string type_reference_name() {
    const auto root = peek();
    if (root.empty()) fail("expected a type or namespace reference");
    ++position;
    const auto member = active_namespace_members.find(root);
    const bool scoped_type = member != active_namespace_members.end() &&
        (aliases.count(member->second) || declared_types.count(member->second));
    if (peek() != "." && (scoped_type || local_types.contains(root) || module.lexical_type_names.count(root)))
      return root;
    const auto scope = namespace_reference_scope(module.namespaces, active_namespace, root);
    if (scope.empty()) return root;
    std::string path;
    const auto& members = module.namespaces.at(scope);
    for (unsigned depth = 0; depth < 32; ++depth) {
      expect(".");
      if (peek() != "default" && !source_alias_identifier(peek())) fail("expected source namespace member");
      if (!path.empty()) path += ".";
      path += peek(); ++position;
      const auto leaf = members.find(path);
      if (leaf != members.end()) return leaf->second;
      const auto prefix = path + ".";
      const auto nested = members.lower_bound(prefix);
      if (nested == members.end() || nested->first.rfind(prefix, 0) != 0)
        fail("source namespace member is not exported: " + root + "." + path);
    }
    fail("source namespace path exceeds 32 members");
  }
  void reference_type_arguments(Expression& value) {
    if (peek() == "<" && (value.kind != "name" || !active_type_parameters.count(value.text))) {
      const auto close = generic_reference_close(tokens, position);
      const auto after = close + 1 < tokens.size() ? tokens.at(close + 1).text : "invalid";
      const bool reference_end = after.empty() || after == ";" || after == "," || after == ")" || after == "]" || after == "}" || after == ":" || after == "?" || after == "??" || after == "==" || after == "!=" || after == "?." ||
          (close + 1 < tokens.size() && implicit_terminator(tokens, close + 1));
      if (close < tokens.size() && (after == "(" || reference_end)) {
        ++position;
        do {
          value.type_arguments.push_back(scalar_type());
          if (value.type_arguments.size() > 16) fail("generic type argument limit exceeded");
        } while (take(","));
        expect(">");
      }
    }
  }
  Expression named_reference(const std::string& name) {
    Expression value{"name", name, {}};
    reference_type_arguments(value);
    if (value.kind != "call" && take("(")) {
      value.kind = "call";
      if (!take(")")) {
        do { value.arguments.push_back(call_argument()); } while (take(",") && peek() != ")");
        expect(")");
      }
    }
    return value;
  }
  Expression enum_member(const std::string& type) {
    expect(".");
    const auto& member = peek();
    const auto members = foreign_bindings.enum_members.find(type);
    if (members == foreign_bindings.enum_members.end())
      fail("enum member access requires a type discovered from a C++ header");
    if (!members->second.count(member)) fail("unknown scoped C++ enum member: " + member);
    ++position;
    return Expression{"enum-member", member, {}, type};
  }
  std::string class_qualifier(const std::string& name) const {
    if (active_type_parameters.count(name)) return {};
    if (local_types.contains(name)) {
      const auto type = local_types.resolve(name);
      if (class_type_name(type)) return type.substr(6, type.find(':', 6) - 6);
      return {};
    }
    const auto qualifier = module.class_qualifiers.find(name);
    if (qualifier != module.class_qualifiers.end()) return qualifier->second;
    const auto type = aliases.find(name);
    if (type != aliases.end() && class_type_name(type->second))
      return type->second.substr(6, type->second.find(':', 6) - 6);
    return {};
  }
  std::size_t position = 0;
  unsigned depth = 0;
  std::vector<Function> lifted_arrows;
  std::vector<Function> constructor_helpers;
  std::size_t arrow_ordinal = 0;
  bool starts_arrow() const {
    if (tokens.at(position).text != "(")
      return position + 1 < tokens.size() && tokens.at(position + 1).text == "=>" && source_alias_identifier(peek());
    // A grouped ternary arm can also end in `):`; require a typed
    // parameter prefix before treating that colon as an arrow result type.
    auto first = position + 1;
    if (tokens.at(first).text == "...") ++first;
    bool typed_prefix = true;
    if (tokens.at(first).text != ")") {
      auto after = first + 1;
      const auto opening = tokens.at(first).text;
      if (opening == "{" || opening == "[") {
        const auto closing = opening == "{" ? "}" : "]";
        unsigned nesting = 1;
        while (after < tokens.size() && nesting != 0) {
          if (tokens.at(after).text == opening) ++nesting;
          if (tokens.at(after).text == closing) --nesting;
          ++after;
        }
      }
      if (opening != "{" && opening != "[" && !source_alias_identifier(opening)) return false;
      if (after >= tokens.size()) return false;
      const auto& following = tokens.at(after).text;
      typed_prefix = following == ":";
      if (!typed_prefix && following != "," && following != ")") return false;
    }
    unsigned nesting = 0;
    for (auto i = position; i < tokens.size(); ++i) {
      if (tokens.at(i).text == "(") ++nesting;
      if (tokens.at(i).text == ")" && --nesting == 0)
        return i + 1 < tokens.size() && ((typed_prefix && tokens.at(i + 1).text == ":") || tokens.at(i + 1).text == "=>");
    }
    return false;
  }
  Expression local_arrow() {
    Function function; function.name = "$arrow_" + std::to_string(arrow_ordinal++);
    function.local_arrow = true;
    function.declaration_namespace = active_namespace;
    inherit_arrow_type_parameters(function, active_type_parameter_order, active_type_parameter_constraints);
    // Check the enclosing creation site before a nested lifted function body,
    // so unsupported captures are diagnosed at their lexical boundary.
    const auto lifted_index = lifted_arrows.size();
    lifted_arrows.push_back(Function{});
    std::vector<Statement> bindings;
    if (peek() == "(") bindings = signature(function, true);
    else {
      const auto name = identifier();
      if (name == "this") fail("value receiver requires a function declaration");
      function.parameters.push_back(Parameter{name, ""});
      function.contextual_arrow_parameters = true;
    }
    if (function.contextual_arrow_parameters && has_default_parameters(function.parameters))
      fail("arrow parameters with defaults require an explicit parameter list with types");
    expect("=>");
    if (peek() == "{") function.body = block();
    else {
      function.inferred_expression_arrow = function.result_type.empty();
      Statement result;
      if (function.result_type == "void") result = lower_call_statement(expression());
      else { result.kind = "return"; result.value = expression(); }
      function.body.push_back(result);
    }
    function.body.insert(function.body.begin(), bindings.begin(), bindings.end());
    const auto reference = local_arrow_reference(function);
    lifted_arrows.at(lifted_index) = function;
    return reference;
  }
  const std::string& peek() const { return tokens.at(position).text; }
  bool take(const std::string& text) {
    if (peek() != text) return false;
    ++position;
    return true;
  }
  [[noreturn]] void fail(const std::string& message) const {
    throw SourceError(message, tokens.at(position).offset);
  }
  void expect(const std::string& text) { if (!take(text)) fail("expected '" + text + "'"); }
  void terminator() {
    if (!take(";") && !implicit_terminator(tokens, position)) fail("expected ';'");
  }
  std::string identifier(bool allow_type_alias = false) {
    const auto text = peek();
    if (text == "defer" || text == "try" || text == "catch" || text == "throw" || text == "finally") fail("reserved cleanup/error-handling keyword");
    if (text.empty() || !((text.at(0) >= 'a' && text.at(0) <= 'z') ||
        (text.at(0) >= 'A' && text.at(0) <= 'Z') || text.at(0) == '_')) fail("expected identifier");
    const auto scalar = allow_type_alias ? source_scalar_type(text) : scalar_name(text);
    if (text == "CppValue" || text == "Union" || text == "Channel" || text == "Task" || text == "interface" || text == "BoundedBox" || text == "CppEnum" || text == "CppUnscopedEnum" || text == "CppObject" || text == "Box" || text == "Ref" || text == "Array" || text == "Map" || text == "trap" || text == "null" || text == "type" || text == "function" || text == "return" || !scalar.empty() || text == "void" ||
        text == "let" || text == "const" || text == "if" || text == "else" || text == "true" || text == "false" ||
        text == "while" || text == "for" || text == "do" || text == "switch" || text == "case" || text == "default" || text == "break" || text == "continue") fail("reserved identifier");
    ++position;
    return text;
  }
  Expression call_argument() {
    if (take("...")) return Expression{"argument-spread", "", {expression()}};
    return expression();
  }
  Expression expression(int minimum = 1) {
    if (++depth > 128) fail("expression nesting limit exceeded");
    Expression left;
    const auto scoped_member = active_namespace_members.find(peek());
    const bool scoped_type = scoped_member != active_namespace_members.end() &&
        (aliases.count(scoped_member->second) || declared_types.count(scoped_member->second)) &&
        !active_type_parameters.count(peek()) && !local_types.contains(peek()) && !module.lexical_type_names.count(peek());
    if (starts_arrow()) { left = local_arrow(); }
    else if (scoped_member != active_namespace_members.end() && !scoped_type &&
        !module.lexical_type_names.count(peek()) &&
        !active_type_parameters.count(peek()) && !local_types.contains(peek()) &&
        !(position + 1 < tokens.size() && tokens.at(position + 1).text == "." && !namespace_reference_scope(module.namespaces, active_namespace, peek()).empty())) {
      // Preserve lexical value lookup before global type casts or intrinsic
      // spellings. Local value shadowing is resolved on the parsed tree.
      const auto name = peek(); ++position; left = named_reference(name);
    } else if (scoped_type || (!local_types.contains(peek()) &&
        !namespace_reference_scope(module.namespaces, active_namespace, peek()).empty())) {
      const auto name = type_reference_name();
      const auto type = scalar_name(name);
      if (native_enum_type(type) && peek() == ".") {
        left = enum_member(type);
      } else if (complex_type(type)) {
        expect("("); auto real = expression(); expect(","); auto imag = expression(); take(","); expect(")");
        left = Expression{"complex-new", "", {real, imag}, type};
      } else if (numeric_type(type)) {
        expect("("); auto value = expression(); take(","); expect(")");
        left = Expression{"convert", type, {value}, type};
      } else left = named_reference(name);
    } else if (take("$template-begin")) {
      left.kind = "template-literal";
      const std::string prefix = "$template-text:";
      while (true) {
        if (peek().rfind(prefix, 0) != 0) fail("expected template text");
        if (++nodes > 128) fail("expression size limit exceeded");
        left.arguments.push_back(Expression{"string-literal", peek().substr(prefix.size()), {}, "string"});
        ++position;
        if (take("$template-end")) break;
        expect("$template-expression");
        left.arguments.push_back(expression());
        expect("$template-expression-end");
      }
    }
    else if (!peek().empty() && (peek().front() == '"' || peek().front() == '\'')) {
      left = Expression{"string-literal", string_literal_hex(peek()), {}, "string"}; ++position;
    }
    else if (take("new")) {
      if (peek() == "Channel" || peek() == "Atomic") {
        const bool atomic = take("Atomic");
        if (!atomic) expect("Channel");
        expect("<"); const auto element=scalar_type(); expect(">"); expect("(");
        left = atomic ? Expression{"atomic-new", shared_atomic_type(element), {}} : Expression{"channel-new", channel_type(element), {}};
        if(!take(")")) {
          do {left.arguments.push_back(call_argument());} while(take(",") && peek()!=")");
          expect(")");
        }
      } else if (take("Map")) {
        expect("<"); const auto key = scalar_type(); expect(","); const auto value = scalar_type(); expect(">");
        expect("("); left = Expression{"map-new", map_type(key, value), {}};
        if (!take(")")) {
          left.kind = "map-entry-constructor";
          do { left.arguments.push_back(call_argument()); } while (take(",") && peek() != ")");
          expect(")");
        }
      } else {
        const auto type = type_name(peek());
        if (!class_type_name(type)) fail("new requires a declared value class");
        const auto name = type.substr(6, type.find(':', 6) - 6);
        ++position; expect("("); left = Expression{"call", "$class_" + name, {}};
        if (!take(")")) {
          do { left.arguments.push_back(call_argument()); } while (take(",") && peek() != ")");
          expect(")");
        }
      }
    }
    else if (take("{")) {
      left.kind = "record-new";
      if (!take("}")) {
        do {
          if (take("...")) {
            left.fields.push_back("");
            left.arguments.push_back(expression());
          } else {
            const auto token = peek();
            const auto field = record_source_field(token);
            ++position; left.fields.push_back(field);
            if (take(":")) left.arguments.push_back(expression());
            else {
              if (token != field) fail("quoted field requires ':' and a value");
              left.arguments.push_back(Expression{"name", field, {}});
            }
          }
          if (left.fields.size() > 64) fail("record field limit exceeded");
        } while (take(",") && peek() != "}");
        expect("}");
      }
    }
    else if (take("[")) {
      left.kind = "array-new";
      if (!take("]")) {
        do {
          if (take("...")) left.arguments.push_back(Expression{"array-spread", "", {expression()}});
          else left.arguments.push_back(expression());
        } while (take(",") && peek() != "]");
        expect("]");
      }
    } else if (take("(")) { left = expression(); expect(")"); }
    else if (take("-")) {
      // Check the signed spelling as a whole, including each width's minimum.
      if (!peek().empty() && ((peek().at(0) >= '0' && peek().at(0) <= '9') || peek().at(0) == '.')) {
        std::string category;
        const auto text = split_integer_literal_category(peek(), category);
        if (integer_literal_may_be_unsigned(category)) {
          // C++ negates an unsigned literal modulo 2^N; keep the operator.
          left = Expression{"unary", "-", {Expression{"literal", text, {}}}};
          left.arguments.front().literal_category = category;
        } else {
          left = Expression{floating_spelling(text) ? "floating-literal" : "literal", "-" + text, {}};
          left.literal_category = category;
        }
        ++position;
      }
      else left = Expression{"unary", "-", {expression(11)}};
    }
    else if (peek() == "+" || peek() == "!" || peek() == "~") {
      const auto op = peek(); ++position;
      left = Expression{"unary", op, {expression(11)}};
    }
    else if (take("null")) { left = Expression{"function-nil", "", {}}; }
    else if (peek() == "true" || peek() == "false") { left = Expression{"boolean", peek(), {}}; ++position; }
    else if (!peek().empty() && ((peek().at(0) >= '0' && peek().at(0) <= '9') || peek().at(0) == '.')) {
      std::string category;
      const auto text = split_integer_literal_category(peek(), category);
      left = Expression{floating_spelling(text) ? "floating-literal" : "literal", text, {}}; ++position;
      left.literal_category = category;
    } else if ((peek() == "sizeOf" || peek() == "alignOf" || peek() == "offsetOf") && tokens.at(position + 1).text == "<") {
      const auto operation = peek() == "sizeOf" ? "layout-size" : peek() == "alignOf" ? "layout-align" : "layout-offset";
      ++position; expect("<"); const auto type = scalar_type(); expect(">"); expect("(");
      left = Expression{operation, type, {}, "i64"};
      if (left.kind == "layout-offset") {
        do {
          const bool leading_index = left.fields.empty() && take("[");
          auto& field = left.fields.emplace_back();
          if (leading_index) {
            field = "[" + scoped_extent(extent_tokens(tokens, position, "]", "offsetOf index")) + "]";
          } else {
            if (!record_field_name(peek())) fail("offsetOf requires a field or array index path");
            field = peek(); ++position;
          }
          for (const auto& index : fixed_array_suffixes(tokens, position))
            field += "[" + scoped_extent(index) + "]";
        } while (take("."));
      }
      expect(")");
    } else if ((peek() == "tryInteger" || peek() == "saturatingInteger") && tokens.at(position + 1).text == "<") {
      const auto operation = peek() == "tryInteger" ? "float-to-integer" : "integer-convert-saturating";
      ++position; expect("<"); const auto type = scalar_type(); expect(">"); expect("(");
      auto value = expression(); expect(")"); left = Expression{operation, "", {value}, type};
    } else if (peek() == "parseInteger" && tokens.at(position + 1).text == "<") {
      ++position; expect("<"); const auto type = scalar_type(); expect(">"); expect("(");
      auto value = expression();
      std::vector<Expression> arguments{value};
      if (take(",")) arguments.push_back(expression());
      expect(")"); left = Expression{"string-parse-integer", "", arguments, type};
    } else if (peek() == "stringToBytes" && tokens.at(position + 1).text == "<") {
      ++position; expect("<"); const auto length = extent_tokens(tokens, position, ">");
      const auto type = array_type(scoped_extent(length), "u8"); expect("(");
      auto value = expression(); expect(")"); left = Expression{"string-to-bytes", "", {value}, type};
    } else if (peek()=="enumFromValue" && tokens.at(position+1).text=="<") {
      ++position;expect("<");const auto type=scalar_type();expect(">");expect("(");
      auto value=expression();expect(")");left=Expression{"enum-from-value","",{value},type};
    } else if ((peek() == "bitCast" || peek() == "fromBytesLE" || peek() == "fromBytesBE") && tokens.at(position + 1).text == "<") {
      const auto operation = peek() == "bitCast" ? "bit-cast" : peek() == "fromBytesLE" ? "bytes-decode-le" : "bytes-decode-be";
      ++position; expect("<"); const auto type = scalar_type(); expect(">"); expect("(");
      auto value = expression(); expect(")"); left = Expression{operation, type, {value}, type};
    } else if ((active_type_parameters.count(peek()) || local_types.contains(peek())) && tokens.at(position + 1).text == "(") {
      const auto name = peek();
      const auto type = scalar_type();
      expect("("); left = Expression{"type-parameter-call", name, {}, type};
      if (!take(")")) {
        do { left.arguments.push_back(call_argument()); } while (take(",") && peek() != ")");
        expect(")");
      }
    } else if (!class_qualifier(peek()).empty()) {
      left = parse_class_static_reference(tokens, position, class_qualifier(peek()));
      reference_type_arguments(left);
    } else if (!peek().empty() && tokens.at(position + 1).text == "." &&
        !active_type_parameters.count(peek()) && native_enum_type(type_name(peek()))) {
      const auto type = type_name(peek());
      ++position;
      left = enum_member(type);
    } else if (complex_type(scalar_name(peek()))) {
      const auto type = scalar_name(peek()); ++position;
      expect("("); auto real = expression(); expect(","); auto imag = expression(); take(","); expect(")");
      left = Expression{"complex-new", "", {real, imag}, type};
    } else if (numeric_type(scalar_name(peek()))) {
      const auto type = scalar_name(peek()); ++position;
      expect("("); auto value = expression(); take(","); expect(")");
      left = Expression{"convert", type, {value}, type};
    } else {
      left = named_reference(identifier());
    }
    while (peek() == "[" || peek() == "(" || peek() == "?." || peek() == ".") {
      if (take(".")) {
        const auto field = peek();
        if (!member_selector_name(field)) fail("invalid member selector name");
        ++position; left = Expression{"record-field", field, {left}};
        reference_type_arguments(left);
      } else if (take("[")) {
        auto index = expression(); expect("]");
        if (index.kind == "string-literal") {
          left = Expression{"record-field", member_literal_key(index), {left}};
          reference_type_arguments(left);
        }
        else left = Expression{"array-index", "", {left, index}};
      } else {
        const bool optional = take("?."); expect("(");
        Expression call;
        if (!optional && left.kind == "record-field")
          call = Expression{"member-call", left.text, left.arguments};
        else
          call = Expression{optional ? "optional-call" : "indirect-call", "", {left}};
        if (call.kind == "member-call") call.type_arguments = left.type_arguments;
        if (!take(")")) {
          do { call.arguments.push_back(call_argument()); } while (take(",") && peek() != ")");
          expect(")");
        }
        left = call;
      }
      if (++nodes > 128) fail("expression size limit exceeded");
    }
    for (;;) {
      const auto token = value_operator(tokens, position);
      const bool cast = token.text == "as";
      // Like a TypeScript assertion, `as` groups at relational precedence.
      const int precedence = cast ? binary_precedence("<") : binary_precedence(token.text);
      if (precedence < minimum || (cast && tokens.at(position).line_break_before)) break;
      position += token.tokens;
      if (cast) {
        const auto target = primary_type(0);
        local_types.check_expansion(target);
        std::vector<Expression> arguments;
        arguments.push_back(std::move(left));
        left = Expression{"convert", target, std::move(arguments), target};
      } else {
        auto right = expression(precedence + 1);
        std::vector<Expression> arguments;
        arguments.reserve(2);
        arguments.push_back(std::move(left));
        arguments.push_back(std::move(right));
        left = Expression{"binary", token.text, std::move(arguments)};
      }
      // Bound left-associated trees as well as recursive parser calls.
      if (++nodes > 128) fail("expression size limit exceeded");
    }
    // Lower precedence than ||, right-associative in both value branches.
    if (minimum == 1 && take("?")) {
      auto consequent = expression(); expect(":");
      auto alternative = expression();
      left = Expression{"select", "", {left, consequent, alternative}};
      if (++nodes > 128) fail("expression size limit exceeded");
    }
    --depth;
    return left;
  }
  unsigned nodes = 0;
  std::string scalar_type(unsigned rank = 0) {
    auto type = postfix_type(rank);
    unsigned operands = 1;
    while (take("&")) {
      if (++operands > 32) fail("record intersection exceeds 32 operands");
      type = intersect_record_types(type, postfix_type(rank));
      local_types.check_expansion(type);
    }
    local_types.check_expansion(type);
    return type;
  }
  std::string postfix_type(unsigned rank) {
    auto type = primary_type(rank);
    for (const auto& member : native_member_suffixes(tokens, position)) type = native_member_type(type, member);
    const auto extents = fixed_array_suffixes(tokens, position);
    for (auto it = extents.rbegin(); it != extents.rend(); ++it)
      type = array_type(scoped_extent(*it), type);
    return type;
  }
  std::string primary_type(unsigned rank) {
    if (rank > 32) fail("type nesting limit exceeded");
    if (take("Union")) {
      expect("<"); const auto first = scalar_type(rank + 1);
      expect(","); const auto second = scalar_type(rank + 1); expect(">");
      return tagged_union_type(first, second);
    }
    if (take("Atomic")) {
      expect("<"); const auto element = scalar_type(rank + 1); expect(">"); return shared_atomic_type(element);
    }
    if(take("Channel")) {
      expect("<"); const auto element=scalar_type(rank+1); expect(">"); return channel_type(element);
    }
    if (take("Task")) {
      expect("<"); const auto result = scalar_type(rank + 1); expect(">");
      return task_type(result);
    }
    if (take("SharedBox")) {
      expect("<"); const auto element = scalar_type(rank + 1); expect(">");
      return shared_box_type(element);
    }
    if (take("WeakBox")) {
      expect("<"); const auto element = scalar_type(rank + 1); expect(">");
      return shared_box_type(element,true);
    }
    if (take("BoundedBox")) {
      expect("<"); const auto element = scalar_type(rank + 1); expect(">");
      return bounded_box_type(element);
    }
    if (peek() == "CppEnum" || peek() == "CppUnscopedEnum") {
      const bool unscoped = take("CppUnscopedEnum");
      if (!unscoped) expect("CppEnum");
      expect("<");const auto header=string_literal_value(peek());++position;
      expect(",");const auto symbol=string_literal_value(peek());++position;
      expect(",");const auto underlying=scalar_type(rank+1);expect(">");return native_enum_type(header,symbol,underlying,unscoped);
    }
    if (binding_prelude && take("CStruct")) {
      // The binding generator supplies the complete C struct descriptor:
      // declared C++ spelling, header, member order and bit-field widths.
      // KIR validates the descriptor again after the frontend.
      expect("<"); auto type = string_literal_value(peek()); ++position; expect(">");
      if (!native_struct_type(type) || type.find(":c=") == std::string::npos) fail("invalid C struct binding");
      native_struct_fields(type);
      return type;
    }
    if (take("CppObject")) {
      expect("<"); const auto header = string_literal_value(peek()); ++position;
      expect(","); const auto symbol = string_literal_value(peek()); ++position;
      if (take(",")) {
        expect("["); std::vector<NativeClassTemplateArgument> arguments;
        if (peek() != "]") do {
          if (arguments.size() == 16) fail("native class template arguments exceed 16");
          auto& arg = arguments.emplace_back();
          if (take("CppValue")) {
            arg.kind = "constant"; expect("<"); arg.type = scalar_type(rank + 1);
            expect(","); arg.value = native_class_template_literal(tokens, position); expect(">");
          } else { arg.kind = "type"; arg.type = scalar_type(rank + 1); }
        } while (take(","));
        expect("]"); expect(">"); return native_class_template_type(header, symbol, arguments);
      }
      expect(">");
      return native_object_type(header, symbol);
    }
    if (take("Ref")) {
      expect("<"); const auto element = scalar_type(rank + 1); expect(">");
      return reference_type(element);
    }
    if (take("Box")) {
      expect("<"); const auto element = scalar_type(rank + 1); expect(">");
      return owned_value_type(element);
    }
    if (take("Map")) {
      expect("<"); const auto key = scalar_type(rank + 1); expect(","); const auto value = scalar_type(rank + 1); expect(">");
      return map_type(key, value);
    }
    if (take("Array")) {
      expect("<"); const auto element = scalar_type(rank + 1); expect(">");
      return dynamic_array_type(element);
    }
    if (take("{")) {
      RecordFields fields;
      if (!take("}")) {
        do {
          const auto name = record_source_field(peek());
          ++position; expect(":"); fields.emplace_back(name, scalar_type(rank + 1));
          if (fields.size() > 64) fail("record field limit exceeded");
          if (take("}")) break;
          if (!take(",")) terminator();
        } while (!take("}"));
      }
      return record_type(fields);
    }
    if (take("(")) {
      if (peek() != ")" && (position + 1 >= tokens.size() || tokens.at(position + 1).text != ":")) {
        const auto type = scalar_type(rank + 1); expect(")"); return type;
      }
      std::vector<std::string> parameters;
      if (!take(")")) {
        do {
          identifier(); expect(":"); parameters.push_back(scalar_type(rank + 1));
          if (parameters.size() > 64) fail("function type parameter limit exceeded");
        } while (take(",") && peek() != ")");
        expect(")");
      }
      expect("=>");
      const auto result = take("void") ? "void" : scalar_type(rank + 1);
      return function_type(parameters, result);
    }
    if (peek() == "[" && tuple_type_ahead(tokens, position)) {
      expect("[");
        RecordFields fields;
        std::size_t index = 0;
        if (peek() != "]") do {
          if (index == 64) fail("tuple element limit exceeded");
          const auto field = tuple_field_name(index);
          fields.emplace_back(field, scalar_type(rank + 1));
          ++index;
        } while (take(",") && peek() != "]");
        expect("]");
        return record_type(fields);
    }
    if (take("[")) {
      const auto length = extent_tokens(tokens, position, "]");
      const auto extent = scoped_extent(length);
      return array_type(extent, scalar_type(rank + 1));
    }
    if (active_type_parameters.count(peek())) {
      const auto parameter = peek(); ++position;
      const auto constraint = active_type_parameter_constraints.at(parameter);
      return generic_parameter_type(parameter, constraint);
    }
    const auto type = type_name(type_reference_name());
    if (type.empty()) fail("expected value type");
    return type;
  }
  unsigned block_depth = 0;
  unsigned conditional_depth = 0;
  std::size_t for_ordinal = 0;
  std::size_t do_ordinal = 0;
  std::size_t array_logical_ordinal = 0;
  std::size_t destructure_ordinal = 0;
  Expression binding_target(bool assignment) {
    Expression target{"name", identifier(), {}};
    std::size_t selectors = 0;
    while (assignment && (peek() == "." || peek() == "[")) {
      if (++selectors > 32) fail("value write path exceeds 32 selectors");
      if (take(".")) {
        if (!record_field_name(peek())) fail("invalid record field name");
        const auto field = peek(); ++position;
        target = Expression{"record-field", field, {target}};
      } else {
        expect("["); const auto index = expression(); expect("]");
        target = index.kind == "string-literal"
            ? Expression{"record-field", record_literal_key(index), {target}}
            : Expression{"array-index", "", {target, index}};
      }
    }
    return selectors == 0 ? target : Expression{"assignment-target", "", {target}};
  }
  Expression rest_binding(const std::string& kind, bool assignment) {
    const auto target = binding_target(assignment);
    return Expression{kind, target.text, target.arguments};
  }
  Expression binding_pattern(unsigned depth = 0, bool assignment = false) {
    if (depth > 32) fail("binding pattern nesting exceeds 32");
    Expression pattern;
    if (take("[")) {
      pattern.kind = "array-pattern";
      while (!take("]")) {
        if (pattern.arguments.size() == 4096) fail("pattern exceeds 4096 positions");
        if (take(",")) { pattern.arguments.push_back(Expression{}); continue; }
        if (take("...")) {
          pattern.arguments.push_back(rest_binding("array-rest-binding", assignment));
          expect("]"); break;
        }
        pattern.arguments.push_back(binding_pattern(depth + 1, assignment));
        if (take("]")) break;
        expect(",");
      }
    } else if (take("{")) {
      pattern.kind = "record-pattern";
      if (!take("}")) {
        do {
          if (take("...")) {
            pattern.fields.push_back("");
            pattern.arguments.push_back(rest_binding("record-rest-binding", assignment));
            expect("}"); return pattern;
          }
          if (pattern.arguments.size() == 64) fail("record pattern exceeds 64 fields");
          const auto field = record_source_field(peek());
          pattern.fields.push_back(field);
          if (position + 1 < tokens.size() && tokens.at(position + 1).text == ":") {
            ++position; expect(":"); pattern.arguments.push_back(binding_pattern(depth + 1, assignment));
          } else pattern.arguments.push_back(Expression{"name", identifier(), {}});
        } while (take(",") && peek() != "}");
        expect("}");
      }
    } else pattern = binding_target(assignment);
    return pattern;
  }
  Statement update_statement(const std::string& name, const std::string& op) {
    Statement s; s.kind = "assign"; s.name = name; s.operation = op;
    s.value = Expression{"binary", op, {Expression{"name", name, {}}, Expression{"update-unit", "", {}}}};
    return s;
  }
  std::vector<Statement> declarations() {
    const auto kind = peek(); ++position;
    std::vector<Statement> result;
    do {
      if (peek() == "{") {
        const auto fields = binding_pattern();
        const auto type = take(":") ? scalar_type() : "";
        expect("="); nodes = 0;
        const auto expanded = lower_destructuring(kind, fields, expression(), type, destructure_ordinal++);
        result.insert(result.end(), expanded.begin(), expanded.end());
        continue;
      }
      if (peek() == "[") {
        const auto names = binding_pattern();
        const auto type = take(":") ? scalar_type() : "";
        expect("="); nodes = 0;
        const auto expanded = lower_destructuring(kind, names, expression(), type, destructure_ordinal++);
        result.insert(result.end(), expanded.begin(), expanded.end());
        continue;
      }
      Statement s; s.kind = kind; s.name = identifier();
      if (take(":")) {
        s.cpp_alias = native_alias_mode(peek());
        if (!s.cpp_alias.empty()) {
          ++position;
          expect("<"); s.type = scalar_type(); expect(">"); expect("=");
          const bool wrapped = s.cpp_alias.ends_with("pointer");
          if (s.cpp_alias == "pointer" && take("new")) {
            if (scalar_type() != s.type) fail("new must match the CppPtr element type");
            s.cpp_alias = "new-pointer";
            expect("(");
          } else if (wrapped) { expect("addressOf"); expect("("); }
          nodes = 0;
          s.value = expression();
          if (wrapped) expect(")");
          result.push_back(std::move(s));
          continue;
        }
        s.type = scalar_type();
      }
      if (take("=")) {
        nodes = 0; s.value = expression();
      } else if (kind != "let" || !native_union_type(s.type)) {
        fail("expected '='");
      }
      result.push_back(std::move(s));
    } while (take(","));
    return result;
  }
  void array_indices(Statement& s) {
    s.index = expression(); expect("]");
    while (take("[")) {
      if (s.indices.size() == 7) fail("array index rank exceeds 8");
      s.indices.push_back(expression()); expect("]");
    }
  }
  bool starts_record_pattern_assignment() const {
    if (position + 1 >= tokens.size() || tokens.at(position).text != "(" || tokens.at(position + 1).text != "{") return false;
    unsigned nesting = 0;
    for (auto i = position + 1; i < tokens.size(); ++i) {
      const auto& token = tokens.at(i).text;
      if (token == "{") ++nesting;
      if (token == "}" && --nesting == 0)
        return i + 1 < tokens.size() && tokens.at(i + 1).text == "=";
    }
    return false;
  }
  bool starts_array_pattern_assignment() const {
    if (peek() != "[") return false;
    unsigned nesting = 0;
    for (auto i = position; i < tokens.size(); ++i) {
      const auto& token = tokens.at(i).text;
      if (token == "[") ++nesting;
      if (token == "]" && --nesting == 0)
        return i + 1 < tokens.size() && tokens.at(i + 1).text == "=";
    }
    return false;
  }
  Statement simple() {
    Statement s;
    const auto start = position;
    const bool prefix_static = (peek() == "++" || peek() == "--") &&
        position + 1 < tokens.size() && !class_qualifier(tokens.at(position + 1).text).empty();
    if (prefix_static || !class_qualifier(peek()).empty()) {
      std::string prefix;
      if (prefix_static) { prefix = peek().substr(0, 1); ++position; }
      s.index = parse_class_static_reference(tokens, position, class_qualifier(peek()));
      const auto operation = value_operator(tokens, position);
      if (!prefix.empty() || peek() == "++" || peek() == "--" || peek() == "=" || compound_assignment(operation.text)) {
        s.kind = "class-static-write";
        if (!prefix.empty() || peek() == "++" || peek() == "--") {
          s.operation = prefix.empty() ? peek().substr(0, 1) : prefix;
          if (prefix.empty()) ++position;
          s.value = Expression{"update-unit", "", {}};
        } else {
          if (peek() != "=") s.operation = operation.text.substr(0, operation.text.size() - 1);
          position += operation.tokens; s.value = expression();
        }
        return s;
      }
      position = start;
    }
    if (peek() == "new" || !class_qualifier(peek()).empty() ||
        (active_type_parameters.count(peek()) && tokens.at(position + 1).text == "(") ||
        ((numeric_type(scalar_name(peek())) || complex_type(scalar_name(peek()))) && tokens.at(position + 1).text == "(")) {
      return lower_call_statement(expression());
    }
    if (starts_record_write(tokens, position)) {
      std::string prefix;
      if (peek() == "++" || peek() == "--") { prefix = peek().substr(0, 1); ++position; }
      s.name = identifier(); s.kind = "value-set";
      while (peek() == "." || peek() == "[") {
        if (s.path.size() == 32) fail("value write path exceeds 32 selectors");
        ValueStep step;
        if (take(".")) {
          if (!record_field_name(peek())) fail("invalid record field name");
          step.field = peek(); ++position;
        } else {
          expect("["); auto index = expression(); expect("]");
          if (index.kind == "string-literal") step.field = record_literal_key(index);
          else step.index = index;
        }
        s.path.push_back(step);
      }
      if (!prefix.empty() || peek() == "++" || peek() == "--") {
        s.kind = "value-update";
        s.operation = prefix.empty() ? peek().substr(0, 1) : prefix;
        if (prefix.empty()) ++position;
        s.value = Expression{"update-unit", "", {}};
      } else if (compound_assignment(value_operator(tokens, position).text)) {
        const auto token = value_operator(tokens, position);
        s.kind = "value-update"; s.operation = token.text.substr(0, token.text.size() - 1); position += token.tokens;
        s.value = expression();
        if (s.operation == "&&" || s.operation == "||" || s.operation == "??")
          return lower_value_logical(s, array_logical_ordinal++);
      } else { expect("="); s.value = expression(); }
      return s;
    }
    const auto token = peek();
    const bool literal = token == "true" || token == "false" || token == "null" || token == "-" || token == "+" || token == "!" || token == "~" || token == "$template-begin" ||
        (!token.empty() && (token.front() == '"' || token.front() == '\'' || (token.front() >= '0' && token.front() <= '9')));
    if (peek() == "(" || peek() == "?." || literal || (peek() == "[" && !starts_array_pattern_assignment())) {
      if (starts_record_pattern_assignment()) {
        ++position;
        const auto fields = binding_pattern(0, true); expect("=");
        s.kind = "block";
        s.body = lower_destructuring("assign", fields, expression(), "", destructure_ordinal++);
        expect(")"); return s;
      }
      return lower_call_statement(expression());
    }
    if (peek() == "[") {
      const auto names = binding_pattern(0, true); expect("=");
      s.kind = "block";
      s.body = lower_destructuring("assign", names, expression(), "", destructure_ordinal++);
      return s;
    }
    if (peek() == "++" || peek() == "--") {
      const auto op = peek().substr(0, 1); ++position;
      const auto name = identifier();
      if (take("[")) {
        s.kind = "array-update"; s.name = name; array_indices(s);
        s.operation = op; s.value = Expression{"update-unit", "", {}}; return s;
      }
      return update_statement(name, op);
    }
    {
      s.kind = "assign"; s.name = identifier();
      if (indexed_call_statement(tokens, position)) {
        position = start;
        return lower_call_statement(expression());
      }
      if (take("[")) {
        s.kind = "array-set"; array_indices(s);
        if (peek() == "++" || peek() == "--") {
          s.kind = "array-update"; s.operation = peek().substr(0, 1); ++position;
          s.value = Expression{"update-unit", "", {}}; return s;
        }
        if (compound_assignment(value_operator(tokens, position).text)) {
          const auto token = value_operator(tokens, position);
          s.kind = "array-update"; s.operation = token.text.substr(0, token.text.size() - 1); position += token.tokens;
          s.value = expression();
          if (s.operation == "??" || s.operation == "&&" || s.operation == "||") return lower_array_logical(s, array_logical_ordinal++);
          return s;
        }
        expect("="); s.value = expression(); return s;
      }
      if (call_statement_continuation(value_operator(tokens, position).text)) {
        position = start;
        return lower_call_statement(expression());
      }
      if (peek() == "++" || peek() == "--") {
        const auto op = peek().substr(0, 1); ++position;
        s = update_statement(s.name, op);
      } else if (compound_assignment(value_operator(tokens, position).text)) {
        const auto token = value_operator(tokens, position);
        const auto op = token.text.substr(0, token.text.size() - 1); position += token.tokens;
        s.operation = op;
        s.value = Expression{"binary", op, {Expression{"name", s.name, {}}, expression()}};
      } else { expect("="); s.value = expression(); }
    }
    return s;
  }
  std::vector<Statement> action_list() {
    std::vector<Statement> result;
    do { nodes = 0; result.push_back(simple()); } while (take(","));
    return result;
  }
  Statement for_statement() {
    expect("(");
    const auto pattern_start = position + 1;
    if ((peek() == "let" || peek() == "const") && pattern_start < tokens.size() &&
        (tokens.at(pattern_start).text == "{" || tokens.at(pattern_start).text == "[")) {
      auto end = pattern_start;
      unsigned nesting = 0;
      for (; end < tokens.size(); ++end) {
        const auto& token = tokens.at(end).text;
        if (token == "{" || token == "[") ++nesting;
        if ((token == "}" || token == "]") && --nesting == 0) break;
      }
      if (end + 1 < tokens.size() && tokens.at(end + 1).text == "of") {
        const auto kind = peek(); ++position;
        const auto pattern = binding_pattern(); expect("of");
        nodes = 0; const auto source = expression(); expect(")");
        auto body = block();
        return lower_pattern_range(kind, pattern, source, body, for_ordinal++, destructure_ordinal++);
      }
    }
    if ((peek() == "let" || peek() == "const") && position + 2 < tokens.size() && tokens.at(position + 2).text == "of") {
      const auto kind = peek(); ++position;
      const auto name = identifier(); expect("of");
      nodes = 0; auto source = expression(); expect(")");
      auto body = block();
      return lower_range(kind, name, source, body, for_ordinal++);
    }
    std::vector<Statement> initializer, decision, update;
    if (!take(";")) {
      initializer = (peek() == "let" || peek() == "const") ? declarations() : action_list();
      expect(";");
    }
    Expression condition{"boolean", "true", {}};
    if (!take(";")) { nodes = 0; condition = decision_expression(decision, true); expect(";"); }
    if (!take(")")) { update = action_list(); expect(")"); }
    auto body = block();
    if (!decision.empty()) {
      for (const auto& binding : initializer)
        if ((binding.kind == "let" || binding.kind == "const") && binding.name == decision.front().name)
          fail("duplicate local: " + binding.name);
      return lower_for_decision(std::move(initializer), std::move(decision), std::move(condition),
                                std::move(update), std::move(body), for_ordinal++);
    }
    return lower_for(std::move(initializer), std::move(condition), std::move(update), std::move(body));
  }
  Statement conditional() {
    if (++conditional_depth > 64) fail("conditional nesting limit exceeded");
    Statement s; s.kind = "if";
    expect("(");
    auto initializer = conditional_initializer();
    s.value = decision_expression(initializer, true); expect(")"); s.body = block();
    if (take("else")) {
      if (take("if")) {
        const auto offset = tokens.at(position - 1).offset;
        auto alternative = conditional();
        alternative.source_location.offset = offset;
        s.alternative.push_back(std::move(alternative));
      }
      else s.alternative = block();
    }
    --conditional_depth;
    return lower_scoped_initializer(initializer, s);
  }
  std::vector<Statement> conditional_initializer() {
    // Only a top-level semicolon separates a selection initializer from the
    // decision. A declaration may itself be the decision when none is present.
    unsigned nesting = 0;
    for (auto i = position; i < tokens.size(); ++i) {
      const auto& token = tokens.at(i).text;
      if (token == ";" && nesting == 0) {
        auto initializer = (peek() == "let" || peek() == "const") ? declarations() : action_list();
        expect(";"); nodes = 0;
        return initializer;
      }
      if (token == "(" || token == "[" || token == "{") ++nesting;
      else if (token == ")" || token == "]" || token == "}") {
        if (nesting == 0) break;
        --nesting;
      }
    }
    return {};
  }
  // Mark only source decisions, before for/do lowering embeds them under
  // logical operators. Ordinary operands elsewhere keep their declared types.
  static Expression boolean_decision(Expression value, bool declaration = false) {
    Expression test{"decision-boolean", declaration ? "condition declaration" : "condition", {}};
    test.arguments.push_back(std::move(value));
    return test;
  }
  Expression decision_expression(std::vector<Statement>& bindings, bool contextual_boolean) {
    if (peek() != "let" && peek() != "const") {
      if (contextual_boolean) return boolean_decision(expression());
      return expression();
    }
    const auto kind = peek(); ++position;
    Statement binding; binding.kind = kind; binding.name = identifier();
    if (take(":")) binding.type = scalar_type();
    expect("="); nodes = 0; binding.value = expression();
    Expression value{"name", binding.name, {}};
    bindings.push_back(std::move(binding));
    if (contextual_boolean) return boolean_decision(std::move(value), true);
    return value;
  }
  Statement switch_statement() {
    Statement s; s.kind = "switch";
    expect("(");
    auto initializer = conditional_initializer();
    s.value = decision_expression(initializer, false); expect(")"); expect("{");
    while (!take("}")) {
      SwitchCase c;
      if (take("case")) { nodes = 0; c.value = expression(); }
      else { expect("default"); c.is_default = true; }
      expect(":"); c.body = block(true); s.cases.push_back(c);
    }
    return lower_scoped_initializer(initializer, s);
  }
  Statement while_statement() {
    Statement s; s.kind = "while";
    expect("(");
    std::vector<Statement> decision;
    s.value = decision_expression(decision, true); expect(")"); s.body = block();
    if (decision.empty()) return s;
    return lower_while_decision(std::move(s), std::move(decision));
  }
  Statement trap_statement() {
    Statement s; s.kind = "trap";
    expect("("); expect(")"); terminator();
    return s;
  }
  std::vector<Statement> block(bool case_body = false) {
    if (++block_depth > 64) fail("block nesting limit exceeded");
    if (!case_body) expect("{");
    local_types.enter();
    std::vector<Statement> body;
    while (case_body ? peek() != "case" && peek() != "default" && peek() != "}" : !take("}")) {
      Statement s;
      const auto start = tokens.at(position).offset;
      auto offset = start;
      nodes = 0;
      std::string label;
      if (position + 1 < tokens.size() && tokens.at(position + 1).text == ":") {
        label = identifier(); expect(":");
        if (peek() != "for" && peek() != "while" && peek() != "do") fail("label requires a loop");
      }
      if (take("type")) {
        if (case_body) fail("case-local type aliases require an explicit braced block");
        const auto name = peek(); ++position;
        local_types.begin(name, module, active_type_parameters);
        expect("=");
        const auto type = scalar_type(); terminator();
        local_types.finish(name, type);
        continue;
      } else if (take("defer")) {
        if (case_body) fail("case-local defer requires an explicit braced block");
        if (implicit_terminator(tokens, position)) fail("defer requires a call on the same line");
        s.kind = "defer"; s.value = expression(); terminator();
      } else if (take("try")) {
        s.kind = "try"; s.body = block(); expect("catch"); expect("(");
        s.name = identifier(); s.type = take(":") ? scalar_type() : "i64";
        if (s.type != "i64") fail("catch binding requires int64");
        expect(")"); s.alternative = block();
      } else if (take("throw")) {
        if (implicit_terminator(tokens, position)) fail("throw requires an error code on the same line");
        s.kind = "throw"; s.value = expression(); terminator();
      } else if (take("trap")) {
        s = trap_statement();
      } else if (take("return")) {
        s.kind = "return";
        if (peek() != ";" && !implicit_terminator(tokens, position)) s.value = expression();
        terminator();
      }
      else if (peek() == "let" || peek() == "const") {
        if (case_body) fail("case-local declarations require an explicit braced block");
        auto list = declarations(); terminator();
        for (auto& declaration : list) declaration.source_location.offset = start;
        body.insert(body.end(), list.begin(), list.end());
        continue;
      } else if (take("if")) {
        s = conditional();
      } else if (take("while")) {
        s = while_statement();
      } else if (take("for")) {
        s = for_statement();
      } else if (take("switch")) {
        s = switch_statement();
      } else if (take("do")) {
        auto body = block();
        expect("while"); expect("("); nodes = 0;
        auto condition = boolean_decision(expression()); expect(")"); terminator();
        s = lower_do(std::move(condition), std::move(body), do_ordinal++);
      } else if (peek() == "break" || peek() == "continue") {
        s.kind = peek(); ++position;
        if (peek() != ";" && !implicit_terminator(tokens, position)) s.label = identifier();
        terminator();
      } else if (tokens.at(position).koichiro_target != std::string::npos) {
        offset = tokens.at(position).koichiro_target;
        const auto annotations = koichiro_annotations();
        check_cpp_annotation_placement(annotations.cpp);
        if (!annotations.review.empty()) fail("@llm requires a named source function");
        if (!annotations.borrows.empty()) fail("@borrows applies to a source function parameter");
        if (annotations.has_contracts()) fail("Koichiro function contracts require a named source function");
        if (annotations.box_raii && peek() != "{") fail("@raii applies to a named source function or block");
        const bool calls = !annotations.call_targets.empty();
        const bool arena = annotations.arena || annotations.arena_alloc;
        if (annotations.goto_noreturn) {
          const auto target = "@goto_noreturn requires trap() or a standalone assert(...)";
          if (annotations.goto_backward || annotations.goto_finally || annotations.adopts || annotations.variant || annotations.escapes ||
              annotations.copy || annotations.mem || annotations.allocator || annotations.move ||
              calls || arena || annotations.maintains || annotations.box_raii) fail(target);
          if (take("trap")) {
            s = trap_statement();
          } else {
            if (peek() != "assert") fail(target);
            s = simple();
            if (s.kind != "discard") fail(target);
            terminator();
          }
          s.koichiro_goto_noreturn = true;
          block_requires_koichiro = true;
          block_koichiro_checks.insert(annotations.checks.begin(), annotations.checks.end());
        } else if (annotations.goto_backward) {
          if (annotations.adopts || annotations.goto_finally || annotations.variant || annotations.escapes || annotations.copy || annotations.mem || annotations.allocator ||
              annotations.move || calls || arena || annotations.maintains || annotations.box_raii ||
              block_depth != 1 || !take("while"))
            fail("@goto_backward requires a top-level while loop in a function body");
          s = while_statement();
          s.koichiro_goto_backward = true;
          block_requires_koichiro = true;
          block_koichiro_checks.insert(annotations.checks.begin(), annotations.checks.end());
        } else if (annotations.adopts || annotations.goto_finally) {
          const auto target = annotations.adopts ? "@adopts requires a push of a freshly constructed Box" :
              "@goto_finally requires an indexed insertion of a freshly constructed Box";
          if ((annotations.adopts && annotations.goto_finally) || annotations.variant || annotations.escapes || arena ||
              annotations.copy || annotations.mem || annotations.allocator || annotations.move || calls ||
              annotations.maintains || annotations.box_raii) fail(target);
          if (peek() == "let" || peek() == "const") {
            if (case_body) fail("case-local declarations require an explicit braced block");
            if (tokens.at(position + 1).text == "{" || tokens.at(position + 1).text == "[") fail(target);
            auto list = declarations();
            if (list.size() != 1) fail(target);
            s = std::move(list.front());
          } else {
            s = simple();
            if (s.kind != "discard") fail(target);
          }
          s.koichiro_adopts = annotations.adopts;
          s.koichiro_goto_finally = annotations.goto_finally;
          block_requires_koichiro = true;
          block_koichiro_checks.insert(annotations.checks.begin(), annotations.checks.end());
          terminator();
        } else if (annotations.copy || annotations.mem || annotations.allocator || annotations.move || annotations.variant || annotations.escapes || calls || arena) {
          const auto target = calls ? "@calls requires a single local callback declaration" :
              arena ? "Koichiro arena annotations require one numeric Array literal declaration" :
              annotations.variant ? "@variant requires a single local declaration initialized by a scalar Array read" :
              annotations.escapes ? "@escapes requires a single local declaration initialized with box(...)" :
              annotations.allocator ? "@allocator requires a single named declaration initialized with box(...)" :
              annotations.mem ? "@mem requires a single named declaration initialized with box(...)" :
              annotations.copy ? "@copy requires a single named Box declaration" :
              "@move requires a single named Box declaration or simple assignment";
          const bool declaration = peek() == "let" || peek() == "const";
          if ((arena && (annotations.copy || annotations.mem || annotations.allocator || annotations.move ||
                        calls || annotations.variant || annotations.escapes)) ||
              ((annotations.variant || annotations.escapes) &&
                (annotations.copy || annotations.mem || annotations.allocator || annotations.move || calls ||
                 (annotations.variant && annotations.escapes))) ||
              annotations.maintains || (annotations.copy && annotations.move) ||
              (annotations.mem && (annotations.copy || annotations.move)) ||
              (calls && (annotations.copy || annotations.mem || annotations.allocator || annotations.move)) ||
              (annotations.allocator && (annotations.copy || annotations.mem || annotations.move)) ||
              ((annotations.copy || annotations.mem || annotations.allocator || annotations.variant || annotations.escapes || calls || arena) && !declaration))
            fail(target);
          if (declaration) {
            if (case_body) fail("case-local declarations require an explicit braced block");
            if (tokens.at(position + 1).text == "{" || tokens.at(position + 1).text == "[") fail(target);
            auto list = declarations();
            if (list.size() != 1) fail(target);
            s = std::move(list.front());
          } else {
            s = simple();
            if (s.kind != "assign" || !s.operation.empty()) fail(target);
          }
          s.koichiro_copy = annotations.copy;
          s.koichiro_mem = annotations.mem;
          s.koichiro_allocator = annotations.allocator;
          s.koichiro_move = annotations.move;
          s.koichiro_variant = annotations.variant;
          s.koichiro_escapes = annotations.escapes;
          s.koichiro_arena = annotations.arena;
          s.koichiro_arena_alloc = annotations.arena_alloc;
          s.koichiro_call_targets = annotations.call_targets;
          block_requires_koichiro = true;
          block_koichiro_checks.insert(annotations.checks.begin(), annotations.checks.end());
          terminator();
        } else if (annotations.maintains) {
          if (annotations.requested || !annotations.checks.empty())
            fail("@maintains must annotate an assignment on its own");
          s = simple();
          if (s.kind != "assign" || !s.operation.empty())
            fail("@maintains requires a simple assignment");
          s.maintains_invariant = true;
          terminator();
        } else {
          block_requires_koichiro = block_requires_koichiro || annotations.requested;
          block_box_raii = block_box_raii || annotations.box_raii;
          block_koichiro_checks.insert(annotations.checks.begin(), annotations.checks.end());
          s.kind = "block"; s.body = block();
        }
      } else if (peek() == "{") { s.kind = "block"; s.body = block(); }
      else if (peek() == "delete" && position + 1 < tokens.size() && tokens.at(position + 1).text != "(") {
        ++position;
        s.kind = "cpp-delete";
        s.name = identifier();
        terminator();
      } else { s = simple(); terminator(); }
      if (!label.empty()) label_loop(s, label);
      s.source_location.offset = offset;
      body.push_back(s);
    }
    local_types.leave();
    --block_depth;
    return body;
  }
  std::vector<Statement> signature(Function& fn, bool infer_result = false) {
      std::vector<Statement> bindings;
      expect("(");
      if (!take(")")) {
        do {
          if (fn.rest_parameter) fail("rest parameter must be last");
          const bool rest = take("...");
          Expression pattern;
          std::string name;
          if (peek() == "{" || peek() == "[") {
            pattern = binding_pattern();
            name = "$parameter_" + std::to_string(fn.parameters.size());
          } else name = identifier();
          if (name == "this") {
            if (rest) fail("rest parameter cannot be a receiver");
            if (!fn.parameters.empty() || !fn.foreign_cpp.empty() || fn.name.rfind("$arrow_", 0) == 0)
              fail("value receiver must be the first parameter of a source function");
            fn.value_method = true;
          }
          const bool annotated = take(":");
          if (!annotated && (!infer_result || rest)) fail("expected ':'");
          Parameter parameter{name, ""};
          if (annotated) parameter.cpp_alias = native_alias_mode(peek());
          if (!parameter.cpp_alias.empty()) {
            if (rest || !pattern.kind.empty()) fail("native aliases require named fixed parameters");
            ++position;
            expect("<");
            const bool readonly = take("const");
            parameter.type = scalar_type();
            expect(">");
            if (readonly) parameter.cpp_alias = "const-" + parameter.cpp_alias;
          } else if (annotated) parameter.type = scalar_type();
          fn.contextual_arrow_parameters = fn.contextual_arrow_parameters || !annotated;
          if (rest) {
            if (!pattern.kind.empty() || dynamic_array_element(parameter.type).empty())
              fail("rest parameter requires a named Array<T> value");
            fn.rest_parameter = true;
          }
          if (take("=")) {
            if (rest) fail("rest parameter cannot have a default");
            if (name == "this") fail("value receiver cannot have a default");
            nodes = 0; parameter.default_value = expression();
          }
          fn.parameters.push_back(parameter);
          if (!pattern.kind.empty()) {
            const auto expanded = lower_destructuring("let", pattern, Expression{"name", name, {}}, "", destructure_ordinal++);
            bindings.insert(bindings.end(), expanded.begin(), expanded.end());
          }
        } while (take(",") && peek() != ")");
        expect(")");
      }
      if (infer_result && checking::has_alias_parameters(fn.parameters))
        fail("native alias parameters require named functions");
      if (infer_result && peek() == "=>") return bindings;
      expect(":"); fn.result_type = take("void") ? "void" : scalar_type();
      checking::check_alias_signature(fn);
      return bindings;
  }
  void generic_parameters(Function& fn) {
    if (!take("<")) return;
    do {
      const auto name = identifier();
      std::string constraint = "any";
      if (take("extends")) {
        constraint = peek(); ++position;
        if (constraint != "integer" && constraint != "signedInteger" &&
            constraint != "unsignedInteger" && constraint != "comparable" && constraint != "ordered" && constraint != "number" && constraint != "floating")
          fail("supported generic constraints are 'integer', 'signedInteger', 'unsignedInteger', 'comparable', 'ordered', 'number' and 'floating'");
      }
      if (!active_type_parameters.insert(name).second) fail("duplicate generic type parameter");
      active_type_parameter_constraints.emplace(name, constraint);
      active_type_parameter_order.push_back(name);
      fn.type_parameters.push_back(name);
      fn.type_parameter_constraints.push_back(constraint);
      const auto type_default = take("=") ? scalar_type() : "";
      if (type_default.empty() && !fn.type_parameter_defaults.empty() && !fn.type_parameter_defaults.back().empty())
        fail("required type parameters cannot follow defaulted type parameters");
      fn.type_parameter_defaults.push_back(type_default);
      if (fn.type_parameters.size() > 16) fail("generic type parameter limit exceeded");
    } while (take(","));
    expect(">");
  }
  struct KoichiroAnnotations {
    bool requested = false;
    bool maintains = false;
    bool copy = false;
    bool move = false;
    std::set<std::string> borrows;
    std::set<std::string> checks;
    bool must_use = false;
    bool nothrow = false;
    std::string review;
    std::set<std::string> moves;
    std::set<std::string> frees;
    std::string ownership_overlay;
    SourceContractPackage contract_package;
    bool owns_result = false;
    bool box_raii = false;
    bool mem = false;
    bool allocator = false;
    bool adopts = false;
    bool goto_finally = false;
    bool goto_noreturn = false;
    bool variant = false;
    bool escapes = false;
    bool arena = false;
    bool arena_alloc = false;
    bool goto_backward = false;
    std::vector<Expression> call_targets;
    std::map<std::string, std::string> minimums;
    std::map<std::string, ParameterOrder> orders;
    std::map<std::string, std::string> reference_effects;
    CPPImportAnnotations cpp;
    bool has_invariants() const { return !minimums.empty() || !orders.empty(); }
    bool has_contracts() const { return must_use || nothrow || has_invariants() || !reference_effects.empty() || !moves.empty() || !frees.empty() || owns_result || !contract_package.name.empty(); }
    bool any() const { return requested || maintains || box_raii || !review.empty() || !borrows.empty() || !checks.empty() || has_contracts(); }
  };
  void parameter_invariant(KoichiroAnnotations& annotations) {
    expect("(");
    auto lower = identifier();
    if (take("==") || take("===")) {
      const auto upper = identifier();
      expect(")");
      if (lower == upper) fail("@invariant relation requires two distinct parameters");
      if (annotations.orders.count(lower) || annotations.orders.count(upper))
        fail("@invariant equality conflicts with another parameter relation");
      annotations.orders.emplace(lower, ParameterOrder{upper, false});
      annotations.orders.emplace(upper, ParameterOrder{lower, false});
      return;
    }
    const bool descending = take(">");
    const bool inclusive = descending ? take("=") : take("<=");
    if (!descending && !inclusive) expect("<");
    const auto next = peek();
    if (descending && (next == "-" ||
        (!next.empty() && next.front() >= '0' && next.front() <= '9'))) {
      const bool negative = take("-");
      const auto digits = peek();
      if (digits.empty() || digits.find_first_not_of("0123456789") != std::string::npos ||
          (digits.front() == '0' && (negative || digits.size() > 1)))
        fail("@invariant requires a decimal integer lower bound");
      ++position;
      auto bound = negative ? "-" + digits : digits;
      if (!inclusive) {
        std::int64_t value = 0;
        const auto end = bound.data() + bound.size();
        const auto parsed = std::from_chars(bound.data(), end, value);
        if (parsed.ec != std::errc{} || parsed.ptr != end ||
            value == std::numeric_limits<std::int64_t>::max())
          fail("@invariant strict lower bound cannot be represented");
        bound = std::to_string(value + 1);
      }
      if (!annotations.minimums.emplace(lower, bound).second)
        fail("duplicate @invariant parameter: " + lower);
    } else {
      auto upper = identifier();
      if (descending) std::swap(lower, upper);
      if (lower == upper) fail("@invariant relation requires two distinct parameters");
      if (!annotations.orders.emplace(lower, ParameterOrder{upper, !inclusive}).second)
        fail("duplicate @invariant relation for: " + lower);
    }
    expect(")");
  }
  void read_ownership_overlay(KoichiroAnnotations& annotations) {
    if (!annotations.ownership_overlay.empty() || !annotations.moves.empty() || annotations.owns_result)
      fail("@contract cannot be combined with another ownership annotation on the same function");
    annotations.ownership_overlay = identifier();
    expect("{");
    do {
      if (take("moves")) {
        expect(":");
        do {
          const auto operand = identifier();
          if (!annotations.moves.insert(operand).second) fail("duplicate @moves parameter: " + operand);
        } while (peek() != "," && peek() != "}");
      } else if (take("owns")) {
        if (annotations.owns_result) fail("duplicate @owns annotation");
        annotations.owns_result = true;
      } else fail("@contract supports moves and owns ownership clauses");
    } while (take(","));
    expect("}");
  }
  void read_contract_package(SourceContractPackage& package) {
    if (!package.name.empty()) fail("duplicate @contracts_for annotation");
    package.name = identifier();
    expect("{"); expect("version"); expect(":");
    package.version = quoted_text();
    expect(","); expect("requires"); expect(":");
    do {
      const auto macro = peek();
      if (!source_alias_identifier(macro)) fail("@contracts_for requires a build definition name");
      ++position;
      std::string value;
      if (take("=")) {
        value = peek();
        if (value.empty() || value == "}") fail("@contracts_for requires a value after =");
        ++position;
      }
      package.requires_definitions.emplace_back(macro, value);
    } while (peek() != "}");
    expect("}");
  }
  void read_koichiro_annotation(KoichiroAnnotations& annotations, const std::string& raw) {
    expect("@");
    if (take("koichiro")) {
      if (annotations.requested) fail("duplicate @koichiro annotation");
      annotations.requested = true;
    } else if (take("must_use")) {
      if (annotations.must_use) fail("duplicate @must_use annotation");
      annotations.must_use = true;
    } else if (take("nothrow")) {
      if (annotations.nothrow) fail("duplicate @nothrow annotation");
      annotations.nothrow = true;
    } else if (take("llm")) {
      if (!annotations.review.empty()) fail("duplicate @llm annotation");
      const auto first = raw.find_first_not_of(" \t", 4);
      if (first == std::string::npos) fail("@llm requires a review note");
      annotations.review = raw.substr(first, raw.find_last_not_of(" \t") - first + 1);
    } else if (take("moves")) {
      if (!annotations.ownership_overlay.empty()) fail("@contract and inline ownership annotations cannot be combined");
      expect("(");
      const auto operand = identifier();
      expect(")");
      if (!annotations.moves.insert(operand).second) fail("duplicate @moves parameter: " + operand);
    } else if (take("frees")) {
      expect("(");
      const auto operand = identifier();
      expect(")");
      if (!annotations.frees.insert(operand).second) fail("duplicate @frees parameter: " + operand);
    } else if (take("owns")) {
      if (!annotations.ownership_overlay.empty()) fail("@contract and inline ownership annotations cannot be combined");
      if (annotations.owns_result) fail("duplicate @owns annotation");
      annotations.owns_result = true;
    } else if (take("contract")) {
      read_ownership_overlay(annotations);
    } else if (take("contracts_for")) {
      read_contract_package(annotations.contract_package);
    } else if (take("raii")) {
      if (annotations.box_raii) fail("duplicate @raii annotation");
      expect("(");
      const auto owner = peek();
      const auto alias = aliases.find(owner);
      if (owner != "Box" && (alias == aliases.end() || owned_value_element(alias->second).empty()))
        fail("@raii requires Box or a Box type alias");
      ++position;
      expect(")");
      annotations.box_raii = true;
    } else if (take("copy")) {
      if (annotations.copy) fail("duplicate @copy annotation");
      annotations.copy = true;
    } else if (take("mem")) {
      if (annotations.mem) fail("duplicate @mem annotation");
      annotations.mem = true;
    } else if (take("allocator")) {
      if (annotations.allocator) fail("duplicate @allocator annotation");
      annotations.allocator = true;
    } else if (take("adopts")) {
      if (annotations.adopts) fail("duplicate @adopts annotation");
      annotations.adopts = true;
    } else if (take("goto_finally")) {
      if (annotations.goto_finally) fail("duplicate @goto_finally annotation");
      annotations.goto_finally = true;
    } else if (take("goto_noreturn")) {
      if (annotations.goto_noreturn) fail("duplicate @goto_noreturn annotation");
      annotations.goto_noreturn = true;
    } else if (take("variant")) {
      if (annotations.variant) fail("duplicate @variant annotation");
      annotations.variant = true;
    } else if (take("escapes")) {
      if (annotations.escapes) fail("duplicate @escapes annotation");
      annotations.escapes = true;
    } else if (take("arena")) {
      if (annotations.arena) fail("duplicate @arena annotation");
      annotations.arena = true;
    } else if (take("arena_alloc")) {
      if (annotations.arena_alloc) fail("duplicate @arena_alloc annotation");
      annotations.arena_alloc = true;
    } else if (take("goto_backward")) {
      if (annotations.goto_backward) fail("duplicate @goto_backward annotation");
      annotations.goto_backward = true;
    } else if (take("move")) {
      if (annotations.move) fail("duplicate @move annotation");
      annotations.move = true;
    } else if (take("calls")) {
      if (!annotations.call_targets.empty()) fail("duplicate @calls annotation");
      expect("(");
      do {
        annotations.call_targets.emplace_back(Expression{"name", identifier(), {}});
      } while (take(","));
      expect(")");
    } else if (take("invariant")) {
      parameter_invariant(annotations);
    } else if (take("list")) {
      if (!annotations.cpp.list.first.empty()) fail("duplicate @list annotation");
      const auto node = identifier();
      expect("{"); expect("link"); expect(":");
      const auto link = identifier();
      expect("}");
      annotations.cpp.list = {node, link};
    } else if (take("drains")) {
      if (!annotations.cpp.drains.empty()) fail("duplicate @drains annotation");
      expect("(");
      annotations.cpp.drains = identifier();
      expect(")");
    } else if (take("unsafe")) {
      if (!annotations.cpp.unsafe_release.empty()) fail("duplicate @unsafe annotation");
      expect("("); expect("free"); expect("(");
      annotations.cpp.unsafe_release = identifier();
      expect(")"); expect(")");
    } else if (take("distinct")) {
      if (!annotations.cpp.distinct.empty()) fail("duplicate @distinct annotation");
      expect("(");
      const auto helper = identifier();
      expect(":");
      const auto first = identifier();
      expect(",");
      const auto second = identifier();
      expect(")");
      if (first == second) fail("@distinct requires two distinct native parameter names");
      annotations.cpp.distinct = {helper, first, second};
    } else if (take("refcounted")) {
      read_refcounted(annotations.cpp.refcounted);
    } else if (take("realloc")) {
      if (!annotations.cpp.realloc.first.empty()) fail("duplicate @realloc annotation");
      expect("(");
      const auto owner = identifier();
      expect(":");
      const auto result = identifier();
      expect(")");
      if (owner == result) fail("@realloc requires a distinct result pointer");
      annotations.cpp.realloc = {owner, result};
    } else if (take("longjmps")) {
      if (!annotations.cpp.jumping_helper.empty()) fail("duplicate @longjmps annotation");
      expect("(");
      annotations.cpp.jumping_helper = identifier();
      expect(")");
    } else if (take("longjmps_to")) {
      if (!annotations.cpp.jump_target.first.empty()) fail("duplicate @longjmps_to annotation");
      expect("(");
      const auto helper = identifier();
      expect(":");
      const auto parameter = identifier();
      expect(")");
      annotations.cpp.jump_target = {helper, parameter};
    } else if (take("acquires")) {
      read_lock_handoff(annotations.cpp, "acquires");
    } else if (take("releases")) {
      read_lock_handoff(annotations.cpp, "releases");
    } else if (take("requires_lock")) {
      read_lock_handoff(annotations.cpp, "requires_lock");
    } else if (take("lock_class")) {
      if (annotations.cpp.lock_classes.size() == 2) fail("expected at most two @lock_class annotations");
      expect("(");
      const auto mutex = identifier();
      expect(":");
      const auto name = identifier();
      expect(")");
      annotations.cpp.lock_classes.emplace_back(mutex, name);
    } else if (take("lock_order")) {
      if (!annotations.cpp.lock_order.first.empty()) fail("duplicate @lock_order annotation");
      expect("(");
      const auto first = identifier();
      expect("<");
      const auto second = identifier();
      expect(")");
      annotations.cpp.lock_order = {first, second};
    } else if (take("guarded_by")) {
      if (!annotations.cpp.guarded_field.empty()) fail("duplicate @guarded_by annotation");
      expect("(");
      const auto record = identifier();
      expect(".");
      const auto field = identifier();
      expect(":");
      const auto mutex = identifier();
      expect(")");
      annotations.cpp.guarded_field = {record, field, mutex};
    } else if (take("counted_by")) {
      if (!annotations.cpp.counted_by.first.empty()) fail("duplicate @counted_by annotation");
      expect("(");
      const auto pointer = identifier();
      expect(":");
      const auto count = identifier();
      expect(")");
      if (pointer == count) fail("@counted_by requires distinct native parameter names");
      annotations.cpp.counted_by = {pointer, count};
    } else if (take("unique")) {
      if (!annotations.cpp.unique.empty()) fail("duplicate @unique annotation");
      expect("(");
      annotations.cpp.unique = identifier();
      expect(")");
    } else if (take("returns_into")) {
      if (!annotations.cpp.returns_into.empty()) fail("duplicate @returns_into annotation");
      expect("(");
      annotations.cpp.returns_into = identifier();
      expect(")");
    } else if (take("nullable")) {
      if (annotations.cpp.nullable) fail("duplicate @nullable annotation");
      annotations.cpp.nullable = true;
    } else if (take("nonnull")) {
      if (!annotations.cpp.nonnull.empty()) fail("duplicate @nonnull annotation");
      expect("(");
      annotations.cpp.nonnull = identifier();
      expect(")");
    } else if (peek() == "preserves" || peek() == "invalidates") {
      const auto effect = peek();
      ++position;
      expect("(");
      do {
        const auto parameter = identifier();
        if (!annotations.reference_effects.emplace(parameter, effect).second)
          fail("duplicate reference contract for parameter: " + parameter);
      } while (take(","));
      expect(")");
    } else if (take("maintains")) {
      if (annotations.maintains) fail("duplicate @maintains annotation");
      annotations.maintains = true;
    } else if (take("borrows")) {
      expect("(");
      const auto name = identifier();
      expect(")");
      if (!annotations.borrows.insert(name).second) fail("duplicate @borrows parameter: " + name);
    } else {
      const auto name = peek();
      const auto check = source_koichiro_axis(name);
      if (check.empty()) fail("unknown Koichiro annotation: @" + name);
      ++position;
      if (!annotations.checks.emplace(check).second) fail("duplicate @" + name + " annotation");
    }
    if (!peek().empty()) fail("unexpected text after Koichiro comment annotation");
  }
  void read_refcounted(CPPRefcountContract& contract) {
    if (!contract.type.empty()) fail("duplicate @refcounted annotation");
    contract.type = identifier();
    std::map<std::string, std::string*> fields{
        {"count", &contract.count}, {"retain", &contract.retain},
        {"release", &contract.release}, {"destroy", &contract.destroy}};
    expect("{");
    do {
      const auto field = identifier();
      const auto output = fields.find(field);
      if (output == fields.end()) fail("unknown or duplicate @refcounted field: " + field);
      expect(":");
      *output->second = identifier();
      fields.erase(output);
    } while (take(","));
    expect("}");
    if (contract.count.empty() || contract.retain.empty() || contract.release.empty())
      fail("@refcounted requires count, retain and release");
  }
  void read_lock_handoff(CPPImportAnnotations& annotations, const std::string& directive) {
    expect("(");
    const auto helper = identifier();
    expect(":");
    const auto parameter = identifier();
    expect("-");
    expect(">");
    const auto field = identifier();
    expect(")");
    if (!annotations.lock_handoff.emplace(directive, std::make_pair(helper, parameter + "->" + field)).second)
      fail("duplicate @" + directive + " annotation");
  }
  KoichiroAnnotations koichiro_annotations() {
    KoichiroAnnotations annotations;
    const auto start = position;
    while (tokens.at(position).koichiro_target != std::string::npos) ++position;
    for (auto index = start; index < position; ++index) {
      const auto& comment = tokens.at(index);
      if (peek().empty() || comment.koichiro_target != tokens.at(position).offset)
        fail("Koichiro comment requires a supported source declaration or statement");
      const auto tag = comment.text.substr(0, comment.text.find_first_of(" \t"));
      auto words = lex(tag == "@llm" ? tag : comment.text);
      for (auto& word : words) word.offset += comment.offset;
      Parser(words, module, foreign_bindings, extent_depth, active_namespace).read_koichiro_annotation(annotations, comment.text);
    }
    return annotations;
  }
  void check_annotated_borrows(const Function& fn, std::set<std::string> borrows) const {
    for (const auto& param : fn.parameters) {
      if (borrows.erase(param.name) && !has_source_borrow_contract(param.type))
        fail("@borrows requires a task, channel or shared/weak handle parameter: " + param.name);
    }
    if (!borrows.empty()) fail("@borrows names an unknown parameter: " + *borrows.begin());
  }
  void check_cpp_annotation_placement(const CPPImportAnnotations& annotations) const {
    if (!annotations.unsafe_release.empty()) fail("@unsafe review requires import cpp");
    if (!annotations.distinct.empty()) fail("@distinct requires import cpp");
    if (!annotations.refcounted.type.empty()) fail("@refcounted requires import cpp");
    if (!annotations.realloc.first.empty()) fail("@realloc requires import cpp");
    if (annotations.has_jump()) fail("@longjmps and @longjmps_to require import cpp");
    if (annotations.has_locks()) fail("Koichiro lock annotations require import cpp");
    if (!annotations.list.first.empty() || !annotations.drains.empty()) fail("@list and @drains require import cpp");
    if (!annotations.counted_by.first.empty()) fail("@counted_by requires import cpp");
    if (!annotations.unique.empty()) fail("@unique requires import cpp");
    if (!annotations.returns_into.empty()) fail("@returns_into requires import cpp");
    if (annotations.nullable) fail("@nullable requires import cpp");
    if (!annotations.nonnull.empty()) fail("@nonnull requires import cpp");
  }
public:
  Parser(const std::vector<Token>& input_tokens, const AliasModule& input,
         const CPPBindings& bindings, unsigned type_expression_depth,
         const std::string& namespace_scope = "")
    : module(input), tokens(input_tokens), aliases(input.types), declared_types(input.declared_types), foreign_bindings(bindings), extent_depth(type_expression_depth), active_namespace(namespace_scope), active_namespace_members(namespace_visible_members(input.namespaces, namespace_scope)) {}
  explicit Parser(const AliasModule& input, const CPPBindings& bindings)
    : Parser(input.tokens, input, bindings, 0, input.declaration_namespace) {}
  Expression extent_expression() {
    auto value = expression();
    if (!peek().empty()) fail("unexpected token in array length expression");
    return value;
  }
  CPPBindings cpp_bindings() {
    CPPBindings result;
    binding_prelude = true;
    std::set<std::pair<std::string, std::string>> names;
    while (!peek().empty()) {
      expect("declare"); expect("cpp");
      const auto library = quoted_text();
      const auto name = quoted_text();
      if (!names.emplace(library, name).second) fail("duplicate C++ binding");
      if (names.size() > 256) fail("C++ binding limit exceeded");
      if (take("enum")) {
        auto type = scalar_type();
        if (!native_enum_type(type)) fail("C++ enum binding requires a native enum type");
        if (take("{")) {
          std::set<std::string> members;
          if (!take("}")) {
            do {
              auto member = quoted_text();
              if ((!member_selector_name(member) && member != "_") || !members.insert(std::move(member)).second)
                fail("invalid or duplicate C++ enum member");
            } while (take(","));
            expect("}");
          }
          const auto [existing, inserted] = result.enum_members.try_emplace(type, std::move(members));
          if (!inserted && existing->second != members) fail("inconsistent C++ enum members for the same type");
        }
        result.types.emplace(std::pair{library, name}, std::move(type));
      } else if (take("type")) {
        result.types.emplace(std::pair{library, name}, scalar_type());
      } else {
        Function fn;
        fn.foreign_library = library; fn.foreign_name = name; fn.foreign_cpp = quoted_text();
        if (fn.foreign_cpp.empty()) fail("missing C++ contract");
        expect("function"); fn.name = identifier();
        const auto bindings = signature(fn);
        if (!bindings.empty() || has_default_parameters(fn.parameters) || fn.rest_parameter)
          fail("C++ declarations require plain parameters without defaults or rest");
        result.functions.push_back(std::move(fn));
      }
      terminator();
    }
    return result;
  }
  std::vector<Function> program() {
    std::vector<Function> functions;
    while (!peek().empty()) {
      const auto annotations = koichiro_annotations();
      const auto offset = tokens.at(position).offset;
      if (annotations.copy) fail("@copy requires a single named Box declaration");
      if (annotations.mem) fail("@mem requires a single named declaration initialized with box(...)");
      if (annotations.allocator) fail("@allocator requires a single named declaration initialized with box(...)");
      if (annotations.adopts) fail("@adopts requires a push of a freshly constructed Box");
      if (annotations.goto_finally) fail("@goto_finally requires an indexed insertion of a freshly constructed Box");
      if (annotations.goto_noreturn) fail("@goto_noreturn requires trap() or a standalone assert(...)");
      if (annotations.variant) fail("@variant requires a single local declaration initialized by a scalar Array read");
      if (annotations.escapes) fail("@escapes requires a single local declaration initialized with box(...)");
      if (annotations.arena || annotations.arena_alloc) fail("Koichiro arena annotations require one numeric Array literal declaration");
      if (annotations.goto_backward) fail("@goto_backward requires a top-level while loop in a function body");
      if (!annotations.call_targets.empty()) fail("@calls requires a single local callback declaration");
      if (annotations.move) fail("@move requires a single named Box declaration or simple assignment");
      if (annotations.maintains) fail("@maintains requires a simple assignment");
      if (take("import")) {
        if (peek() != "cpp" && !native_import_at(tokens, position - 1)) fail("source imports require --source-file");
        if (!annotations.review.empty()) fail("@llm requires a named source function");
        if (annotations.box_raii) fail("@raii applies to a named source function or block");
        if (!annotations.borrows.empty()) fail("@borrows applies to a source function parameter");
        if (!annotations.checks.empty()) fail("Koichiro analysis axes apply to a source function or block");
        if (annotations.has_contracts()) fail("Koichiro function contracts require a named source function");
        cpp_import(functions, annotations.requested, annotations.cpp); continue;
      }
      check_cpp_annotation_placement(annotations.cpp);
      active_namespace = module.declaration_namespace;
      if (take("$namespace-function")) { active_namespace = peek(); ++position; }
      active_namespace_members = namespace_visible_members(module.namespaces, active_namespace);
      const bool public_export = take("export");
      const bool c_export = public_export && take("c");
      const bool arrow = take("const");
      if (arrow && annotations.any())
        fail("Koichiro annotations require a named function declaration");
      const bool constructor = !arrow && take("$class-function");
      const bool custom_constructor = !arrow && take("$class-constructor");
      const bool class_getter = !arrow && take("$class-getter");
      const bool class_setter = !arrow && take("$class-setter");
      const bool static_getter = !arrow && take("$class-static-getter");
      const bool static_setter = !arrow && take("$class-static-setter");
      const bool static_method = static_getter || static_setter || (!arrow && take("$class-static"));
      const bool class_member = class_getter || class_setter || static_method || (!arrow && take("$class-method"));
      std::string method_name;
      if (class_member) { method_name = peek(); ++position; }
      if (!arrow) expect("function");
      Function fn;
      fn.source_location.offset = offset;
      block_requires_koichiro = false;
      block_box_raii = false;
      block_koichiro_checks.clear();
      if (constructor || custom_constructor || class_member) { fn.name = peek(); ++position; }
      else if (arrow && class_static_target_name(peek())) { fn.name = peek(); ++position; }
      else fn.name = identifier();
      if (!annotations.ownership_overlay.empty() && annotations.ownership_overlay != fn.name)
        fail("@contract must name the function it annotates: " + fn.name);
      fn.class_member = class_member; fn.value_method_name = method_name;
      fn.class_getter = class_getter;
      fn.class_setter = class_setter;
      fn.class_static_getter = static_getter;
      fn.named_function = !arrow;
      fn.module_arrow = arrow;
      fn.public_export = public_export;
      fn.c_export = c_export;
      fn.declaration_namespace = active_namespace;
      if (arrow && take(":")) {
        if (c_export) fail("C ABI constant exports are not supported");
        fn.result_type = scalar_type();
        if (!comparable_value_type(fn.result_type))
          fail("module constants require integer, boolean, string or comparable aggregate values");
        expect("="); nodes = 0; fn.constant_value = expression(); terminator();
        fn.global_constant = true;
        functions.push_back(std::move(fn));
        continue;
      }
      if (arrow) {
        expect("=");
        if (peek() != "(" && peek() != "<")
          fail("module constants require an explicit type and a compile-time initializer without runtime function calls");
      }
      generic_parameters(fn);
      if (!fn.type_parameters.empty() && (c_export || (class_member && !supports_static_method_generics(fn) && !supports_instance_method_generics(fn)) || constructor || custom_constructor))
        fail("generic declarations require source functions or module arrows without C ABI or unsupported member exports");
      const auto bindings = signature(fn);
      check_annotated_borrows(fn, annotations.borrows);
      if (annotations.has_contracts() && (class_member || constructor || custom_constructor || fn.value_method))
        fail("Koichiro function contracts require a standalone function");
      if (annotations.has_invariants() && (public_export || !fn.type_parameters.empty() ||
          fn.rest_parameter))
        fail("@invariant requires a private nongeneric function with fixed parameters");
      if (!annotations.reference_effects.empty() &&
          (public_export || !fn.type_parameters.empty() || fn.rest_parameter))
        fail("reference contracts require a private nongeneric function with fixed parameters");
      if (!annotations.moves.empty() && (public_export || !fn.type_parameters.empty() || fn.rest_parameter))
        fail("@moves requires a private nongeneric function with fixed parameters");
      if (!annotations.frees.empty() && (public_export || !fn.type_parameters.empty() || fn.rest_parameter))
        fail("@frees requires a private nongeneric function with fixed parameters");
      if (!annotations.ownership_overlay.empty() && (public_export || !fn.type_parameters.empty() || fn.rest_parameter))
        fail("@contract requires a private nongeneric function with fixed parameters");
      if (!annotations.contract_package.name.empty() && annotations.ownership_overlay.empty())
        fail("@contracts_for requires a named @contract on the same function");
      fn.must_use_result = annotations.must_use;
      fn.no_source_throw = annotations.nothrow;
      fn.parameter_minimums = annotations.minimums;
      fn.parameter_orders = annotations.orders;
      fn.reference_effects = annotations.reference_effects;
      fn.koichiro_review = annotations.review;
      fn.koichiro_moves = annotations.moves;
      fn.koichiro_frees = annotations.frees;
      fn.koichiro_ownership_overlay = !annotations.ownership_overlay.empty();
      fn.koichiro_contract_package = annotations.contract_package;
      fn.koichiro_owns_result = annotations.owns_result;
      if (static_setter && (fn.parameters.size() != 1 || fn.rest_parameter ||
          !fn.parameters.front().default_value.kind.empty() || fn.result_type != "void"))
        fail("static setter requires exactly one nondefault, nonrest value parameter and a void result");
      if (fn.rest_parameter && (constructor || class_getter || static_getter))
        fail("rest parameters are not supported on generated constructors or getters");
      if (static_method && fn.value_method) fail("static method cannot declare a this receiver");
      ClassConstructorInitializer initializer;
      if (custom_constructor) {
        if (fn.value_method) fail("constructor cannot declare a this parameter");
        expect("$class-fields"); Function fields;
        signature(fields); fn.class_fields = std::move(fields.parameters); fn.class_constructor = true;
        if (take("$class-base")) initializer.kind = ClassInitializerKind::base;
        else if (take("$class-delegate")) initializer.kind = ClassInitializerKind::delegation;
        if (initializer.kind != ClassInitializerKind::none) {
          initializer.type = scalar_type(); expect("="); initializer.value = expression(); expect(";");
          if (take("$class-initializer-readonly")) {
            expect("(");
            while (peek() != ")" && !peek().empty()) { initializer.readonly_fields.insert(peek()); ++position; }
            expect(")");
          }
        }
      }
      if (arrow && fn.value_method) fail("value methods require a function declaration");
      if (arrow) expect("=>");
      if (peek() == "{") fn.body = block();
      else if (arrow) {
        nodes = 0;
        Statement result;
        if (fn.result_type == "void") result = lower_call_statement(expression());
        else { result.kind = "return"; result.value = expression(); }
        fn.body.push_back(result);
      } else fail("expected function body");
      fn.require_koichiro = annotations.requested || !annotations.borrows.empty() || block_requires_koichiro;
      fn.koichiro_box_raii = annotations.box_raii || block_box_raii;
      fn.koichiro_checks = annotations.checks;
      fn.koichiro_checks.insert(block_koichiro_checks.begin(), block_koichiro_checks.end());
      const bool explicit_initializer = initializer.kind != ClassInitializerKind::none;
      if (!explicit_initializer) fn.body.insert(fn.body.begin(), bindings.begin(), bindings.end());
      if (class_setter) lower_class_setter_body(fn);
      active_type_parameters.clear();
      active_type_parameter_order.clear();
      active_type_parameter_constraints.clear();
      if (custom_constructor) lower_class_constructor(fn, constructor_helpers, std::move(initializer));
      // Initializer arguments may refer to destructured constructor parameters.
      if (explicit_initializer) fn.body.insert(fn.body.begin(), bindings.begin(), bindings.end());
      if (constructor) {
        if (fn.body.size() != 1 || fn.body.front().kind != "return" || fn.body.front().value.kind != "record-new")
          fail("invalid generated class constructor");
        fn.body.front().value.kind = "class-new";
      }
      if (arrow) terminator();
      functions.push_back(std::move(fn));
    }
    functions.insert(functions.end(), constructor_helpers.begin(), constructor_helpers.end());
    functions.insert(functions.end(), lifted_arrows.begin(), lifted_arrows.end());
    return functions;
  }
};
}
Expression parse_extent_expression(const std::vector<Token>& tokens, const AliasModule& module, unsigned depth,
                                   const std::string& namespace_scope) {
  auto value = Parser(tokens, module, {}, depth, namespace_scope).extent_expression();
  bind_namespace_expression(value, module.namespaces, namespace_scope);
  return value;
}
ParsedSource parse_source(const std::vector<Token>& tokens, unsigned pointer_bits, const std::string& data_model,
    const CPPBindings& bindings, const std::set<std::string>& imported_names,
    const std::map<std::string, Expression>& imported_constants, const std::set<std::string>& local_export_names,
    const std::map<std::string, std::string>& imported_types, const SourceNamespaces& namespaces,
    const std::string& native_struct_scope) {
  const auto cpp_types = collect_cpp_type_imports(tokens, bindings.types);
  auto visible_types = imported_types;
  auto visible_names = imported_names;
  std::map<std::string, std::string> cpp_type_origins;
  for (const auto& [name, type] : cpp_types) {
    if (!visible_names.insert(name).second || !visible_types.emplace(name, type).second)
      throw std::runtime_error("C++ type import conflicts with source import: " + name);
    cpp_type_origins.emplace(name, "$cpp_type:" + type);
  }
  const auto namespace_aliases = collect_namespace_aliases(tokens);
  std::set<std::string> namespace_alias_names;
  for (const auto& [name, unused] : namespace_aliases.targets) { (void)unused; namespace_alias_names.insert(name); }
  const auto declarations = expand_namespace_declarations(namespace_aliases.tokens, namespace_alias_names);
  auto combined_namespaces = namespaces;
  for (const auto& [name, members] : declarations.names) {
    if (visible_names.count(name) || !combined_namespaces.emplace(name, members).second)
      throw std::runtime_error("namespace declaration conflicts with import: " + name);
  }
  auto alias_targets = namespace_aliases.targets;
  alias_targets.insert(declarations.alias_targets.begin(), declarations.alias_targets.end());
  bind_namespace_aliases(alias_targets, combined_namespaces, visible_names);
  const auto classes = expand_value_classes(expand_value_interfaces(declarations.tokens));
  const auto module = resolve_module_declarations(classes.tokens, pointer_bits, data_model, [&bindings](const AliasModule& input) {
        auto functions = Parser(input, bindings).program();
        if (functions.size() != 1 || !functions.front().global_constant)
          throw std::runtime_error("expected one module constant declaration");
        bind_namespace_function_references(functions, input.namespaces);
        return functions.front();
      }, classes.names, visible_names, imported_constants, visible_types, combined_namespaces,
      declarations.declaration_scopes, native_struct_scope);
  auto functions = Parser(module, bindings).program();
  for (const auto& fn : functions)
    if (cpp_types.count(fn.name)) throw std::runtime_error("C++ type import conflicts with declaration: " + fn.name);
  check_source_namespace_bindings(functions, combined_namespaces);
  for (const auto& [name, unused] : combined_namespaces) {
    (void)unused;
    if (module.declared_types.count(name)) throw std::runtime_error("namespace conflicts with type declaration: " + name);
  }
  bind_namespace_function_references(functions, combined_namespaces);
  // Attach policies to nominal result signatures before default/overload
  // preparation. The metadata is checked, then erased with source class types.
  for (const auto& [name, fields] : classes.readonly_fields) {
    const auto& type = module.types.at(name);
    for (auto& function : functions) if (function.result_type == type)
      function.class_readonly_fields.assign(fields.begin(), fields.end());
  }
  prepare_class_inheritance(functions, classes, module.types);
  std::map<std::string, Expression> constant_exports;
  for (const auto& fn : functions) if (fn.global_constant && fn.public_export)
    constant_exports.emplace(fn.name, module.constants.at(fn.name));
  std::map<std::string, Expression> local_export_constants;
  std::map<std::string, std::string> source_types;
  for (const auto& name : local_export_names) {
    const auto value = module.constants.find(name);
    if (value != module.constants.end()) local_export_constants.emplace(name, value->second);
    if (module.declared_types.count(name) || visible_types.count(name)) source_types.emplace(name, module.types.at(name));
  }
  return {std::move(functions), module.declared_types, std::move(constant_exports), std::move(local_export_constants),
      {}, std::move(source_types), std::move(cpp_type_origins)};
}
CPPBindings parse_cpp_bindings(const std::vector<Token>& tokens, unsigned pointer_bits, const std::string& data_model) {
  const auto module = resolve_type_aliases(tokens, pointer_bits, data_model);
  return Parser(module, {}).cpp_bindings();
}
std::vector<Function> parse(const std::vector<Token>& tokens, unsigned pointer_bits, const std::string& data_model,
                           const CPPBindings& bindings) {
  return parse_source(tokens, pointer_bits, data_model, bindings).functions;
}
}

// @spatial
// @initcheck
