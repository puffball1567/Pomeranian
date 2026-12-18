// @koichiro
#include "syntax.hpp"
#include "source_diagnostics.hpp"
#include "operators.hpp"
#include "integer_literals.hpp"
#include "floating_point.hpp"
#include "template_literals.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool letter(char c) {
  return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_';
}
bool digit(char c) { return c >= '0' && c <= '9'; }
}
std::vector<Token> lex(const std::string& source) {
  std::vector<Token> tokens;
  std::vector<Token> koichiro_comments;
  struct TemplateFrame { bool text = true; std::size_t braces = 0; };
  std::vector<TemplateFrame> templates;
  std::size_t pos = 0;
  bool line_break = false;
  const auto emit = [&](Token token) {
    for (auto& comment : koichiro_comments) {
      comment.koichiro_target = token.offset;
      tokens.push_back(std::move(comment));
    }
    koichiro_comments.clear();
    token.line_break_before = line_break;
    tokens.push_back(std::move(token));
    line_break = false;
  };
  while (pos < source.size()) {
    if (!templates.empty() && templates.back().text) {
      const auto start = pos;
      const auto part = read_template_text(source, pos);
      emit(Token{"$template-text:" + part.hex, start});
      emit(Token{part.interpolation ? "$template-expression" : "$template-end", pos});
      if (part.interpolation) templates.back().text = false;
      else templates.pop_back();
      continue;
    }
    const char c = source.at(pos);
    if (c == '`') {
      if (templates.size() == 32) throw std::runtime_error("template nesting exceeds 32");
      emit(Token{"$template-begin", pos++});
      templates.push_back(TemplateFrame{}); continue;
    }
    if (!templates.empty()) {
      if (c == '{') ++templates.back().braces;
      else if (c == '}') {
        if (templates.back().braces == 0) {
          emit(Token{"$template-expression-end", pos++});
          templates.back().text = true; continue;
        }
        --templates.back().braces;
      }
    }
    if (c == ' ' || c == '\n' || c == '\r' || c == '\t') {
      line_break = line_break || c == '\n' || c == '\r'; ++pos; continue;
    }
    if (c == '"' || c == '\'') {
      const auto start = pos++;
      bool closed = false;
      while (pos < source.size()) {
        const auto next = source.at(pos++);
        if (next == '\n' || next == '\r') throw std::runtime_error("newline in string literal");
        if (next == c) { closed = true; break; }
        if (next == '\\') {
          if (pos == source.size() || source.at(pos) == '\n' || source.at(pos) == '\r') throw std::runtime_error("incomplete string escape");
          ++pos;
        }
      }
      if (!closed) throw std::runtime_error("unterminated string literal");
      emit(Token{source.substr(start, pos - start), start}); continue;
    }
    if (source.compare(pos, 2, "//") == 0) {
      auto end = source.find_first_of("\r\n", pos + 2);
      if (end == std::string::npos) end = source.size();
      const auto body = source.find_first_not_of(" \t", pos + 2);
      if (body < end && source.at(body) == '@') {
        const auto before = pos == 0 ? std::string::npos : source.find_last_not_of(" \t", pos - 1);
        if (before == std::string::npos || source.at(before) == '\r' || source.at(before) == '\n')
          koichiro_comments.push_back(Token{source.substr(body, end - body), body, true});
      }
      pos = end;
      continue;
    }
    if (source.compare(pos, 2, "/*") == 0) {
      const auto end = source.find("*/", pos + 2);
      if (end == std::string::npos) throw SourceError("unterminated comment", pos);
      const auto newline = source.find_first_of("\r\n", pos + 2);
      line_break = line_break || (newline != std::string::npos && newline < end);
      pos = end + 2;
      continue;
    }
    // Keep type closers independent of >=, >>= and =>. Only value-context
    // readers reconstruct adjacent greater-than operators from these tokens.
    if (c == '>') { emit(Token{">", pos++}); continue; }
    const auto triple = source.substr(pos, 3);
    if (triple == "..." || triple == "===" || triple == "!==" || compound_assignment(triple)) {
      emit(Token{triple, pos}); pos += 3; continue;
    }
    const auto pair = source.substr(pos, 2);
    if (pair == "?." || pair == "??" || pair == "=>" || pair == "==" || pair == "!=" || pair == "<=" || pair == ">=" || pair == "&&" || pair == "||" ||
        pair == "++" || pair == "--" || pair == "<<" || pair == ">>" || compound_assignment(pair)) {
      emit(Token{pair, pos}); pos += 2; continue;
    }
    if (digit(c) || (c == '.' && pos + 1 < source.size() && digit(source.at(pos + 1)))) {
      const auto start = pos;
      try {
        emit(Token{numeric_literal_token(source, pos), start});
      } catch (const std::runtime_error& error) {
        throw SourceError(error.what(), start);
      }
      continue;
    }
    const auto start = pos++;
    if (letter(c)) {
      while (pos < source.size() && (letter(source.at(pos)) || digit(source.at(pos)))) ++pos;
    } else if (std::string("@.[]():{},;+-*=<>!/%&|^~?").find(c) == std::string::npos) {
      throw SourceError("unsupported character", start);
    }
    emit(Token{source.substr(start, pos - start), start});
  }
  if (!templates.empty()) throw std::runtime_error("unterminated template expression or text");
  emit(Token{"", source.size()});
  return tokens;
}
}

// @spatial
// @initcheck
