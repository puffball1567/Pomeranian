// @koichiro
#include "classes.hpp"
#include "class_operators.hpp"
#include "class_factories.hpp"
#include "class_static_methods.hpp"
#include "class_generic_methods.hpp"
#include "class_parameter_properties.hpp"
#include "class_static_constants.hpp"
#include "class_static_setters.hpp"
#include "records.hpp"
#include "type_aliases.hpp"
#include "terminators.hpp"
#include "operators.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
void append(std::vector<Token>& output, const std::vector<Token>& input) {
  output.insert(output.end(), input.begin(), input.end());
}
bool next_class_member(const std::vector<Token>& input, std::size_t position) {
  for (unsigned i = 0; i < 4 && position + 1 < input.size(); ++i) {
    const auto& name = input.at(position).text;
    const auto& next = input.at(position + 1).text;
    if (name == "operator" && !class_operator_name(value_operator(input, position + 1).text).empty()) return true;
    if ((record_field_name(name) && next == ":") ||
        (member_selector_name(name) && (next == "(" || next == "<"))) return true;
    if (name != "public" && name != "private" && name != "protected" &&
        name != "virtual" && name != "override" && name != "readonly" && name != "static" && name != "get" && name != "set") return false;
    ++position;
  }
  return false;
}
// Preserve original tokens/offsets for diagnostics; generated markers cannot
// be supplied by the source lexer and never reach emitted KIR.
class ClassParser {
  const std::vector<Token>& input;
  std::size_t position;
  ClassModule& module;
  std::vector<Token>& output;
  std::map<std::string, std::set<std::string>>& readonly_fields;
  Token token(const std::string& text) const { return Token{text, input.at(position).offset}; }
  std::string peek() const { return input.at(position).text; }
  bool take(const std::string& text) { if (peek() != text) return false; ++position; return true; }
  void expect(const std::string& text) { if (!take(text)) throw std::runtime_error("expected '" + text + "' in class declaration"); }
  std::vector<Token> balanced(const std::string& open, const std::string& close) {
    const auto start = position; expect(open);
    unsigned depth = 1;
    while (depth != 0) {
      if (peek().empty()) throw std::runtime_error("unterminated class member");
      if (peek() == open) ++depth;
      if (peek() == close) --depth;
      ++position;
    }
    return {input.begin() + start, input.begin() + position};
  }
public:
  ClassParser(const std::vector<Token>& tokens, std::size_t start, ClassModule& target)
      : input(tokens), position(start), module(target), output(target.tokens), readonly_fields(target.readonly_fields) {}
  std::pair<std::string, std::size_t> parse() {
    expect("class"); const auto name = peek();
    if (!source_alias_identifier(name)) throw std::runtime_error("invalid class name: " + name);
    ++position;
    std::vector<ClassFieldTokens> fields;
    const bool derived = take("extends");
    std::string base;
    if (derived) {
      base = peek();
      if (name == base || !module.base_fields.count(base))
        throw std::runtime_error("extends requires an earlier base class without its own base");
      ++position;
      module.bases.emplace(name, base);
      fields = module.base_fields.at(base);
      if (readonly_fields.count(base)) readonly_fields[name] = readonly_fields.at(base);
    }
    expect("{"); std::vector<Token> methods;
    std::vector<ClassConstructorTokens> constructors;
    std::set<std::string> field_names, method_names, getter_names, setter_names, static_names;
    std::map<std::string, bool> property_names;
    for (const auto& field : fields) field_names.insert(field.name);
    unsigned static_count = 0;
    bool has_destructor = false;
    while (!take("}")) {
      if (peek().empty()) throw std::runtime_error("unterminated class declaration");
      if (take(";")) continue;
      if (peek() == "public" && position + 1 < input.size() &&
          input.at(position + 1).text != ":" && input.at(position + 1).text != "(") ++position;
      if ((peek() == "virtual" || peek() == "override") && position + 1 < input.size() &&
          input.at(position + 1).text != "(" && input.at(position + 1).text != ":") {
        const bool overriding = peek() == "override";
        ++position;
        if (overriding != derived || peek() == "constructor" || peek() == "destructor" ||
            position + 1 >= input.size() || input.at(position + 1).text != "(")
          throw std::runtime_error("virtual requires a base method and override requires a derived method");
        auto& marked = overriding ? module.overrides[name] : module.virtuals[name];
        if (!marked.insert(peek()).second) throw std::runtime_error("duplicate virtual method: " + peek());
      }
      bool readonly_field = false;
      if (peek() == "readonly" && position + 2 < input.size() &&
          record_field_name(input.at(position + 1).text) && input.at(position + 2).text == ":") {
        readonly_field = true; ++position;
      }
      auto member = peek();
      const bool static_method = member == "static" && position + 1 < input.size() &&
          input.at(position + 1).text != ":" && input.at(position + 1).text != "(";
      if (static_method) {
        ++position;
        if (peek() == "readonly" && position + 2 < input.size() &&
            record_field_name(input.at(position + 1).text) && input.at(position + 2).text == ":") {
          readonly_field = true; ++position;
        }
        member = peek();
      }
      if (member == "destructor" && input.at(position + 1).text == "(") {
        if (static_method || has_destructor)
          throw std::runtime_error("a class may declare one instance destructor");
        has_destructor = true;
        ++position;
        expect("("); expect(")");
        if (take(":")) expect("void");
        append(methods, {token("$class-method"), token("$destructor"), token("function"),
                         token("$class_destructor$" + name), token("("), token("this"),
                         token(":"), token(name), token(")"), token(":"), token("void")});
        append(methods, balanced("{", "}"));
        continue;
      }
      if (member == "constructor") {
        if (static_method) throw std::runtime_error("static constructor is not supported");
        ++position;
        ClassConstructorTokens constructor;
        constructor.parameters = balanced("(", ")"); constructor.body = balanced("{", "}");
        extract_constructor_initializer(constructor, name, base);
        auto properties = expand_class_parameter_properties(constructor);
        if (!properties.empty() && constructor.initializer_kind == ClassInitializerKind::delegation)
          throw std::runtime_error("delegating constructor cannot declare parameter properties");
        for (auto& property : properties) {
          const auto field = property.field.name;
          if (method_names.count(field) || (field_names.count(field) && !property_names.count(field)))
            throw std::runtime_error("constructor property conflicts with member: " + field);
          const auto previous = property_names.find(field);
          if (previous != property_names.end() && previous->second != property.readonly)
            throw std::runtime_error("constructor property readonly policy differs across overloads: " + field);
          if (previous == property_names.end()) {
            property_names.emplace(field, property.readonly); field_names.insert(field);
            fields.push_back(std::move(property.field));
            if (property.readonly) readonly_fields[name].insert(field);
            if (fields.size() > 64) throw std::runtime_error("class field limit exceeded");
          }
        }
        constructors.push_back(std::move(constructor));
        if (constructors.size() > 64) throw std::runtime_error("class constructor overload limit exceeded");
        continue;
      }
      if (member == "private" || member == "protected")
        throw std::runtime_error("class constructors/modifiers are not supported yet: " + member);
      const bool getter = member == "get" && position + 2 < input.size() &&
          member_selector_name(input.at(position + 1).text) && input.at(position + 2).text == "(";
      const bool setter = member == "set" && position + 2 < input.size() &&
          member_selector_name(input.at(position + 1).text) && input.at(position + 2).text == "(";
      if (getter || setter) { ++position; member = peek(); }
      const bool operator_member = member == "operator" && position + 1 < input.size() &&
          input.at(position + 1).text != ":" && input.at(position + 1).text != "(";
      if (operator_member) {
        if (static_method || getter || setter) throw std::runtime_error("class operators require instance declarations");
        ++position;
        const auto operation = value_operator(input, position);
        member = class_operator_name(operation.text);
        if (member.empty()) throw std::runtime_error("unsupported class operator: " + operation.text);
        position += operation.tokens;
      } else {
        if (!member_selector_name(member) || member == "this")
          throw std::runtime_error("invalid or duplicate class member: " + member);
        ++position;
      }
      const auto type_parameters = parse_class_method_generics(input, position);
      if (operator_member && !type_parameters.empty()) throw std::runtime_error("generic class operators are not supported");
      if (operator_member && peek() != "(") throw std::runtime_error("class operator requires a parameter list");
      if (setter && !type_parameters.empty()) throw std::runtime_error("class setter cannot have type parameters");
      if (!type_parameters.empty() && peek() != "(")
        throw std::runtime_error("generic method requires a parameter list");
      if (peek() == "(") {
        if ((static_method && method_names.count(member) && !static_names.count(member)) ||
            (!static_method && static_names.count(member)))
          throw std::runtime_error("static and instance class member conflict: " + member);
        if (field_names.count(member)) throw std::runtime_error("class method conflicts with field: " + member);
        if ((getter && getter_names.count(member)) || (setter && setter_names.count(member)) ||
            ((getter || setter) && method_names.count(member) && !getter_names.count(member) && !setter_names.count(member)) ||
            (!getter && !setter && (getter_names.count(member) || setter_names.count(member))))
          throw std::runtime_error("class accessor conflicts with member: " + member);
        if ((getter || setter) && member == "constructor") throw std::runtime_error("class accessor cannot be named constructor");
        if (getter) getter_names.insert(member);
        if (setter) setter_names.insert(member);
        if (static_method) {
          static_names.insert(member);
          if (++static_count > 64) throw std::runtime_error("class static method declaration limit exceeded");
        }
        method_names.insert(member);
        auto parameters = balanced("(", ")");
        if (getter && parameters.size() != 2) throw std::runtime_error("class getter cannot have parameters");
        std::vector<Token> result;
        if (setter && peek() == "{") result.push_back(token("void"));
        else {
          expect(":"); const auto result_start = position;
          if (!take("void")) position = alias_type_end(input, position);
          result = {input.begin() + result_start, input.begin() + position};
        }
        if (getter && result.front().text == "void") throw std::runtime_error("class getter requires a value result");
        if (setter && (result.size() != 1 || result.front().text != "void")) throw std::runtime_error("class setter result must be void");
        auto body = balanced("{", "}");
        if (static_method) {
          if (setter) append_class_static_setter(methods, name, member, parameters, body, input.at(position).offset);
          else append_class_static_method(methods, name, member, parameters, result, body, input.at(position).offset, getter, type_parameters);
          continue;
        }
        append(methods, {token(setter ? "$class-setter" : getter ? "$class-getter" : "$class-method"), token(member), token("function"), token((setter ? "$class_setter_" : "$class_method_") + name + "$" + member)});
        append(methods, type_parameters);
        append(methods, {token("("), token("this"), token(":"), token(name)});
        if (parameters.size() > 2) { methods.push_back(token(",")); methods.insert(methods.end(), parameters.begin() + 1, parameters.end() - 1); }
        append(methods, {token(")"), token(":")});
        if (setter) methods.push_back(token(name)); else append(methods, result);
        append(methods, body);
      } else {
        if (!record_field_name(member)) throw std::runtime_error("invalid class field name: " + member);
        if (static_method && !readonly_field)
          throw std::runtime_error("static fields require readonly constant initialization");
        if (method_names.count(member) || !field_names.insert(member).second)
          throw std::runtime_error("invalid or duplicate class field: " + member);
        expect(":"); const auto start = position; position = alias_type_end(input, position);
        ClassFieldTokens field{member, {input.begin() + start, input.begin() + position}, {}};
        if (take("=")) {
          const auto first = position; std::vector<std::string> closing;
          while (!peek().empty()) {
            const auto text = peek();
            const auto previous = position > first ? input.at(position - 1).text : "";
            const bool continuation = binary_precedence(previous) != 0 || previous == "?" || previous == ":" ||
                previous == "." || previous == "new" || previous == "!" || previous == "~" || previous == "=>";
            const bool next_member = next_class_member(input, position);
            if (closing.empty() && (text == ";" || text == "}" ||
                (position > first && implicit_terminator(input, position) && next_member && !continuation))) break;
            if (text == "(" || text == "[" || text == "{") closing.push_back(text == "(" ? ")" : text == "[" ? "]" : "}");
            else if (text == ")" || text == "]" || text == "}") {
              if (closing.empty() || closing.back() != text) throw std::runtime_error("unbalanced class field initializer");
              closing.pop_back();
            }
            ++position;
          }
          if (!closing.empty() || first == position) throw std::runtime_error("invalid class field initializer");
          field.initializer = {input.begin() + first, input.begin() + position};
        }
        if (!take(";") && peek() != "}" && !implicit_terminator(input, position))
          throw std::runtime_error("expected class field terminator");
        if (static_method) {
          if (field.initializer.empty()) throw std::runtime_error("static readonly field requires an initializer");
          if (++static_count > 64) throw std::runtime_error("class static method declaration limit exceeded");
          static_names.insert(member);
          append_class_static_constant(methods, name, member, field.type, field.initializer, input.at(position).offset);
          continue;
        }
        fields.push_back(std::move(field));
        if (readonly_field) readonly_fields[name].insert(member);
        if (fields.size() > 64) throw std::runtime_error("class field limit exceeded");
      }
    }
    take(";");
    // A base with explicit constructors is constructed only through one of
    // them. Such a derived class is a C++ aggregate whose base element is
    // omitted: new Derived(a, b) corresponds to Derived{{}, a, b}. The base is
    // default-initialized first ([dcl.init.aggr]/5, [class.base.init]/9),
    // then each derived field from its argument or its default initializer.
    // One overload per accepted arity keeps initializers in field order.
    // Overload resolution of super() rejects a base without a usable default
    // constructor.
    std::vector<std::vector<ClassFieldTokens>> constructor_fields;
    const auto require_default_base = [&]() {
      if (!module.default_constructors.count(base))
        throw std::runtime_error("implicit base initialization requires a default constructor of " + base +
                                 "; call super(...) explicitly");
    };
    for (const auto& constructor : constructors) if (constructor.implicit_base) require_default_base();
    if (derived && constructors.empty() && module.explicit_constructors.count(base)) {
      require_default_base();
      const auto inherited = module.base_fields.at(base).size();
      auto required = fields.size();
      while (required > inherited && !fields.at(required - 1).initializer.empty()) --required;
      const auto count = fields.size();
      for (auto arity = required; arity <= count; ++arity) {
        constructors.emplace_back();
        constructor_fields.push_back(fields);
        auto& implicit = constructors.back();
        auto& overload_fields = constructor_fields.back();
        implicit.parameters.push_back(token("("));
        implicit.body.push_back(token("{"));
        for (std::size_t i = inherited; i < arity; ++i) {
          auto& field = overload_fields.at(i);
          if (i != inherited) implicit.parameters.push_back(token(","));
          append(implicit.parameters, {token(field.name), token(":")});
          append(implicit.parameters, field.type);
          // A supplied field is initialized from its argument in field order
          // and does not evaluate its default initializer.
          field.initializer = {token(field.name)};
        }
        implicit.parameters.push_back(token(")"));
        implicit.body.push_back(token("}"));
        extract_constructor_initializer(implicit, name, base);
      }
    }
    append(output, {token("type"), token(name), token("="), token("{")});
    for (const auto& field : fields) { append(output, {token(field.name), token(":")}); append(output, field.type); output.push_back(token(";")); }
    append(output, {token("}"), token(";")});
    if (constructors.empty()) append_class_factory(output, name, fields, nullptr, input.at(position).offset);
    else for (std::size_t i = 0; i < constructors.size(); ++i) {
      const auto& constructor = constructors.at(i);
      const std::set<std::string> empty;
      const auto& owner = constructor.initializer_kind == ClassInitializerKind::delegation ? name : base;
      const auto initialized = readonly_fields.find(owner);
      append_class_factory(output, name, constructor_fields.empty() ? fields : constructor_fields.at(i), &constructor, input.at(position).offset,
                           initialized == readonly_fields.end() ? empty : initialized->second);
    }
    if (!derived) {
      module.base_fields.emplace(name, std::move(fields));
      if (!constructors.empty()) module.explicit_constructors.insert(name);
      bool default_constructible = constructors.empty();
      for (const auto& field : module.base_fields.at(name))
        if (constructors.empty() && field.initializer.empty()) default_constructible = false;
      for (const auto& constructor : constructors)
        if (default_constructor_parameters(constructor.parameters)) default_constructible = true;
      if (default_constructible) module.default_constructors.insert(name);
    }
    append(output, methods);
    return {name, position};
  }
};
}
ClassModule expand_value_classes(const std::vector<Token>& tokens) {
  ClassModule module; unsigned braces = 0, parentheses = 0, brackets = 0;
  for (std::size_t i = 0; i < tokens.size(); ++i) {
    const auto& token = tokens.at(i);
    const bool boundary = i == 0 || token.line_break_before || tokens.at(i - 1).text == ";" || tokens.at(i - 1).text == "}";
    const bool class_name_follows = i + 1 < tokens.size() && source_alias_identifier(tokens.at(i + 1).text);
    if (braces == 0 && parentheses == 0 && brackets == 0 && boundary && token.text == "class" && class_name_follows) {
      const auto first = module.tokens.size();
      const auto [name, end] = ClassParser(tokens, i, module).parse();
      if (module.tokens.size() > ClassExpansionTokenLimit)
        throw std::runtime_error("class expansion token limit exceeded");
      module.tokens.at(first).line_break_before = token.line_break_before;
      if (!module.names.insert(name).second) throw std::runtime_error("duplicate class: " + name);
      if (module.names.size() > 64) throw std::runtime_error("class declaration limit exceeded");
      i = end - 1; continue;
    }
    if (token.text == "{") ++braces;
    else if (token.text == "}" && braces != 0) --braces;
    if (token.text == "(") ++parentheses;
    else if (token.text == ")" && parentheses != 0) --parentheses;
    if (token.text == "[") ++brackets;
    else if (token.text == "]" && brackets != 0) --brackets;
    module.tokens.push_back(token);
  }
  return module;
}
}

// @spatial
// @initcheck
