// @koichiro
#include "classes.hpp"
#include <set>

namespace source_frontend {
namespace {
constexpr std::size_t maximum_cases = 64, maximum_expanded_statements = 4096;
bool remove_terminal_break(std::vector<Statement>& body) {
  if (body.empty()) return false;
  auto& last = body.back();
  if (last.kind == "break" && last.label.empty()) { body.pop_back(); return true; }
  if (last.kind == "block") return remove_terminal_break(last.body);
  if (last.kind == "if" && !last.alternative.empty()) {
    const bool left = remove_terminal_break(last.body);
    const bool right = remove_terminal_break(last.alternative);
    return left && right;
  }
  return false;
}
// Loop/switch-local transfers remain inside their original construct. A
// conditional escape from the selected case path requires richer flow state.
bool has_escape(const std::vector<Statement>& body, unsigned nested = 0) {
  for (const auto& s : body) {
    if (s.kind == "return" || s.kind == "trap" ||
        ((s.kind == "break" || s.kind == "continue") && nested == 0)) return true;
    const auto inner = nested + (s.is_loop() || s.kind == "switch" ? 1 : 0);
    if (has_escape(s.body, inner) || has_escape(s.alternative, inner)) return true;
    for (const auto& c : s.cases) if (has_escape(c.body, inner)) return true;
  }
  return false;
}
std::size_t statement_count(const std::vector<Statement>& body) {
  std::size_t count = body.size();
  for (const auto& s : body) {
    if (count > maximum_expanded_statements) return maximum_expanded_statements + 1;
    if (s.kind == "switch") {
      if (s.cases.size() > maximum_cases) return maximum_expanded_statements + 1;
      // Count each nested entry's reached suffix before analyzing its leaves.
      // A chain of aliased fallthrough switches must not multiply unchecked.
      std::size_t suffix = 0;
      for (auto i = s.cases.size(); i > 0; --i) {
        auto part = s.cases.at(i - 1).body;
        if (remove_terminal_break(part)) suffix = 0;
        suffix += statement_count(part); count += suffix;
        if (count > maximum_expanded_statements) return maximum_expanded_statements + 1;
      }
    } else {
      count += statement_count(s.body) + statement_count(s.alternative);
    }
  }
  return count > maximum_expanded_statements ? maximum_expanded_statements + 1 : count;
}
}

bool extract_constructor_switch_initialization(const Statement& statement,
                                               ConstructorInitialization& result,
                                               const std::set<std::string>& initialized) {
  if (statement.kind != "switch" || statement.cases.empty() || statement.cases.size() > maximum_cases) return false;
  bool has_default = false;
  for (const auto& c : statement.cases) has_default = has_default || c.is_default;
  if (!has_default) return false;
  Statement selected = statement;
  std::set<std::string> fresh, written;
  std::size_t expanded = 0;
  for (std::size_t i = 0; i < selected.cases.size(); ++i) {
    auto& entry = selected.cases.at(i);
    entry.body.clear(); entry.fallthrough = false;
    // Each selected entry gets exactly its reached suffix. Case expressions
    // stay on the original switch so the subject and lazy search run once.
    for (std::size_t j = i; j < statement.cases.size(); ++j) {
      auto part = statement.cases.at(j).body;
      const bool stops = remove_terminal_break(part);
      if (has_escape(part)) return false;
      expanded += statement_count(part);
      if (expanded > maximum_expanded_statements) return false;
      entry.body.insert(entry.body.end(), part.begin(), part.end());
      if (stops) break;
    }
    Statement path; path.kind = "block"; path.body = entry.body;
    ConstructorInitialization group;
    if (!extract_constructor_leaf_initialization(path, group, initialized)) return false;
    std::set<std::string> path_fresh;
    for (const auto& field : group.fields) {
      written.insert(field); if (!initialized.count(field)) path_fresh.insert(field);
    }
    if (i == 0) fresh = path_fresh;
    else if (fresh != path_fresh) return false;
  }
  if (fresh.empty()) return false;
  result.fields.assign(written.begin(), written.end());
  result.leaves = {{std::move(selected)}};
  result.value = Expression{"constructor-switch-leaf", "0", {}};
  return true;
}
}

// @spatial
// @initcheck
