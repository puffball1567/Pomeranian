// @koichiro
#include "classes.hpp"
#include <set>

namespace source_frontend {
namespace {
constexpr std::size_t maximum_statements = 4096;
bool within_budget(const std::vector<Statement>& body, std::size_t& count) {
  for (const auto& statement : body) {
    if (++count > maximum_statements) return false;
    if (!within_budget(statement.body, count) || !within_budget(statement.alternative, count)) return false;
    for (const auto& branch : statement.cases)
      if (!within_budget(branch.body, count)) return false;
  }
  return true;
}
// Initialization helpers return their field group, not a constructor object.
// Transfers may leave a contained loop/switch but not the helper boundary.
bool local_transfers(const std::vector<Statement>& body, bool loop = false, bool selection = false) {
  for (const auto& statement : body) {
    if (statement.kind == "return" || statement.kind == "trap") return false;
    if (statement.kind == "break" && !loop && !selection) return false;
    if (statement.kind == "continue" && !loop) return false;
    const bool inner_loop = loop || statement.is_loop();
    const bool inner_selection = selection || statement.kind == "switch";
    if (!local_transfers(statement.body, inner_loop, inner_selection) ||
        !local_transfers(statement.alternative, inner_loop, inner_selection)) return false;
    for (const auto& branch : statement.cases)
      if (!local_transfers(branch.body, inner_loop, inner_selection)) return false;
  }
  return true;
}
void incoming_writes(const std::vector<Statement>& body, const std::set<std::string>& initialized,
                     std::set<std::string>& written) {
  for (const auto& statement : body) {
    if (statement.name == "this" && (statement.kind == "value-set" || statement.kind == "value-update") &&
        !statement.path.empty() && initialized.count(statement.path.front().field))
      written.insert(statement.path.front().field);
    incoming_writes(statement.body, initialized, written);
    incoming_writes(statement.alternative, initialized, written);
    for (const auto& branch : statement.cases) incoming_writes(branch.body, initialized, written);
  }
}
bool arm(const std::vector<Statement>& body, const std::set<std::string>& initialized,
         bool handled, ConstructorInitialization& result,
         const std::set<std::string>& locals = {}) {
  Statement block; block.kind = "block"; block.body = body;
  // Separate an error-only guard from its successful lexical continuation,
  // exactly as the materializer does. The initializer then sees fresh writes
  // on the continuing path without promoting bindings out of the branch.
  split_constructor_continuations(block.body);
  return extract_constructor_leaf_initialization(block, result, initialized, handled, locals);
}
}
bool extract_constructor_try_initialization(const Statement& statement,
                                            ConstructorInitialization& result,
                                            const std::set<std::string>& initialized) {
  std::size_t count = 1;
  if (statement.kind != "try" || !within_budget(statement.body, count) ||
      !within_budget(statement.alternative, count) || !local_transfers(statement.body) ||
      !local_transfers(statement.alternative) || !falls_through(statement.alternative)) return false;
  ConstructorInitialization protected_arm, handler;
  if (!arm(statement.alternative, initialized, false, handler, {statement.name})) return false;
  std::set<std::string> fresh, written;
  for (const auto& field : handler.fields) {
    written.insert(field); if (!initialized.count(field)) fresh.insert(field);
  }
  if (fresh.empty()) return false;
  if (falls_through(statement.body)) {
    if (!arm(statement.body, initialized, true, protected_arm)) return false;
    std::set<std::string> protected_fresh;
    for (const auto& field : protected_arm.fields) {
      written.insert(field); if (!initialized.count(field)) protected_fresh.insert(field);
    }
    if (fresh != protected_fresh) return false;
  } else {
    // A protected arm that only throws contributes no successful field values.
    // Its already initialized parameters still carry their current state into
    // recovery; fresh protected-only declarations stay inside that scope.
    incoming_writes(statement.body, initialized, written);
  }
  result.fields.assign(written.begin(), written.end());
  result.leaves = {{statement}};
  result.value = Expression{"constructor-try-leaf", "0", {}};
  return true;
}
}

// @koichiro
// @spatial
// @initcheck
