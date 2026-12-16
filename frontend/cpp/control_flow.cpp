// @koichiro
#include "syntax.hpp"

namespace source_frontend {
namespace {
constexpr unsigned next = 1, returned = 2, broken = 4, continued = 8, thrown = 16;
unsigned statement_exits(const Statement& s);
unsigned block_exits(const std::vector<Statement>& body) {
  unsigned exits = next;
  for (const auto& s : body) {
    if ((exits & next) == 0) break;
    exits = (exits & ~next) | statement_exits(s);
  }
  return exits;
}
unsigned statement_exits(const Statement& s) {
  if (s.kind == "throw") return thrown;
  if (s.kind == "try") return (block_exits(s.body) & ~thrown) | block_exits(s.alternative);
  if (s.kind == "return" || s.kind == "trap") return returned;
  if (s.kind == "break") return broken;
  if (s.kind == "continue") return continued;
  if (s.kind == "block") return block_exits(s.body);
  if (s.kind == "if") return block_exits(s.body) | block_exits(s.alternative);
  if (s.is_loop()) return next | (block_exits(s.body) & (returned | thrown));
  if (s.kind != "switch") return next;
  unsigned exits = 0, following = 0;
  bool has_default = false;
  for (auto i = s.cases.size(); i > 0; --i) {
    const auto& c = s.cases.at(i - 1);
    has_default = has_default || c.is_default;
    auto current = block_exits(c.body);
    if (c.fallthrough && (current & next) != 0) current = (current & ~next) | following;
    following = current; exits |= current;
  }
  if (!has_default || (exits & broken) != 0) exits |= next;
  return exits & ~broken;
}
}
bool falls_through(const Statement& s) { return (statement_exits(s) & next) != 0; }
bool falls_through(const std::vector<Statement>& body) { return (block_exits(body) & next) != 0; }
bool throws_only(const std::vector<Statement>& body) { return block_exits(body) == thrown; }
}

// @spatial
// @initcheck
