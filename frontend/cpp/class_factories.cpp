// @koichiro file
#include "class_factories.hpp"
#include "terminators.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool constructor_initializer_call(const std::vector<Token>& body, std::size_t position,
                                  const std::string& name) {
  return position + 1 < body.size() && body.at(position).text == name &&
      body.at(position + 1).text == "(" && body.at(position - 1).text != ".";
}
}

void extract_constructor_initializer(ClassConstructorTokens& constructor, const std::string& name,
                                     const std::string& base) {
  auto& body = constructor.body;
  const bool delegates = constructor_initializer_call(body, 1, "this");
  const bool uses_base = !base.empty() && constructor_initializer_call(body, 1, "super");
  // Without super(...) or this(...), a derived constructor default-initializes
  // its base subobject as C++ does for a base omitted from the
  // mem-initializer list ([class.base.init]/9): it behaves as super().
  const bool implicit_base = !base.empty() && !uses_base && !delegates;
  for (std::size_t i = delegates || uses_base ? 2 : 1; i + 1 < body.size(); ++i) {
    if (constructor_initializer_call(body, i, "this")) {
      if (uses_base) throw std::runtime_error("constructor cannot combine super(...) and this(...)");
      throw std::runtime_error("delegating constructor requires exactly one leading this call");
    }
    if ((!base.empty() || delegates) && constructor_initializer_call(body, i, "super")) {
      if (delegates) throw std::runtime_error("constructor cannot combine super(...) and this(...)");
      if (implicit_base) throw std::runtime_error("derived constructor must begin with super(...) when it calls super");
      throw std::runtime_error("derived constructor requires exactly one super call");
    }
  }
  if (implicit_base) {
    const auto token = [offset = body.at(0).offset](const std::string& text) { return Token{text, offset}; };
    constructor.initializer_kind = ClassInitializerKind::base;
    constructor.implicit_base = true;
    constructor.initializer = {token("$class-base"), token(base), token("="), token("new"), token(base),
                               token("("), token(")"), token(";")};
    return;
  }
  if (!delegates && !uses_base) return;

  const std::string keyword = delegates ? "this" : "super";
  const auto& target = delegates ? name : base;
  unsigned depth = 1;
  std::size_t end = 3;
  for (; end < body.size() - 1 && depth != 0; ++end) {
    if (body.at(end).text == "(") ++depth;
    else if (body.at(end).text == ")") --depth;
  }
  if (depth != 0) throw std::runtime_error("unterminated " + keyword + " argument list");
  const auto token = [offset = body.at(1).offset](const std::string& text) { return Token{text, offset}; };
  constructor.initializer_kind = delegates ? ClassInitializerKind::delegation : ClassInitializerKind::base;
  auto& initializer = constructor.initializer;
  initializer = {token(delegates ? "$class-delegate" : "$class-base"),
                 token(target), token("="), token("new"), token(target)};
  initializer.insert(initializer.end(), body.begin() + 2, body.begin() + end);
  initializer.push_back(token(";"));
  if (body.at(end).text == ";") ++end;
  else if (!implicit_terminator(body, end)) throw std::runtime_error(keyword + " requires a statement terminator");
  body.erase(body.begin() + 1, body.begin() + end);
}

bool default_constructor_parameters(const std::vector<Token>& parameters) {
  // Every top-level parameter needs a default argument ([class.default.ctor]/1).
  // Angle brackets nest only in a parameter's type, before its default.
  unsigned depth = 0, angles = 0;
  bool empty = true, defaulted = false;
  for (std::size_t i = 1; i + 1 < parameters.size(); ++i) {
    const auto& text = parameters.at(i).text;
    if (!defaulted && text == "<") ++angles;
    else if (!defaulted && text == ">" && angles != 0) --angles;
    else if (!defaulted && text == ">>" && angles != 0) angles -= angles > 1 ? 2 : 1;
    else if (text == "(" || text == "[" || text == "{") ++depth;
    else if ((text == ")" || text == "]" || text == "}") && depth != 0) --depth;
    else if (angles != 0) {}
    else if (depth == 0 && text == ",") {
      if (!defaulted) return false;
      defaulted = false; continue;
    } else if (depth == 0 && text == "=") defaulted = true;
    empty = false;
  }
  return empty || defaulted;
}

void append_class_factory(std::vector<Token>& output, const std::string& name,
                          const std::vector<ClassFieldTokens>& fields,
                          const ClassConstructorTokens* constructor,
                          std::size_t offset,
                          const std::set<std::string>& initialized_readonly_fields) {
  const auto token = [offset](const std::string& text) { return Token{text, offset}; };
  const auto append = [&output](const std::vector<Token>& input) {
    if (output.size() > ClassExpansionTokenLimit || input.size() > ClassExpansionTokenLimit - output.size())
      throw std::runtime_error("class expansion token limit exceeded");
    output.insert(output.end(), input.begin(), input.end());
  };
  const auto push = [&output](Token value) {
    if (output.size() >= ClassExpansionTokenLimit)
      throw std::runtime_error("class expansion token limit exceeded");
    output.push_back(std::move(value));
  };
  const auto start = output.size();
  if (constructor) {
    append({token("$class-constructor"), token("function"), token("$class_" + name)});
    append(constructor->parameters);
    append({token(":"), token(name), token("$class-fields"), token("(")});
  } else append({token("$class-function"), token("function"), token("$class_" + name), token("(")});
  // Alias stripping must retain the boundary before every generated overload.
  output.at(start).line_break_before = true;
  for (std::size_t i = 0; i < fields.size(); ++i) {
    if (i != 0) push(token(","));
    const auto& field = fields.at(i);
    append({token(field.name), token(":")}); append(field.type);
    if (!field.initializer.empty()) { push(token("=")); append(field.initializer); }
  }
  if (constructor) {
    append({token(")"), token(":"), token("void")});
    append(constructor->initializer);
    if (!initialized_readonly_fields.empty()) {
      append({token("$class-initializer-readonly"), token("(")});
      for (const auto& field : initialized_readonly_fields) push(token(field));
      push(token(")"));
    }
    append(constructor->body);
    return;
  }
  append({token(")"), token(":"), token(name), token("{"), token("return"), token("{")});
  for (std::size_t i = 0; i < fields.size(); ++i) {
    if (i != 0) push(token(","));
    push(token(fields.at(i).name));
  }
  append({token("}"), token(";"), token("}")});
}
}

// @spatial
// @initcheck
