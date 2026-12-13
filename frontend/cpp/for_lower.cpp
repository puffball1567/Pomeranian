// @koichiro file
#include "syntax.hpp"

namespace source_frontend {
Statement lower_for(std::vector<Statement> initializer, Expression condition,
                    std::vector<Statement> update, std::vector<Statement> body,
                    std::size_t ordinal) {
  // Execute the update at the next iteration's head, except on first entry.
  // This preserves continue/break/return without rewriting jumps in nested
  // loops, and keeps update expressions outside the user's body scope.
  const auto first = "$for_first_" + std::to_string(ordinal);
  Statement flag; flag.kind = "let"; flag.name = first; flag.type = "bool";
  flag.value = Expression{"boolean", "true", {}};
  initializer.push_back(flag);
  Statement clear; clear.kind = "assign"; clear.name = first;
  clear.value = Expression{"boolean", "false", {}};
  Statement advance; advance.kind = "if"; advance.value = Expression{"name", first, {}};
  advance.body.push_back(clear); advance.alternative = update;
  Statement stop; stop.kind = "break";
  Statement guard; guard.kind = "if";
  guard.value = Expression{"unary", "!", {condition}}; guard.body.push_back(stop);
  Statement user_body; user_body.kind = "block"; user_body.body = body;
  Statement loop; loop.kind = "while"; loop.value = Expression{"boolean", "true", {}};
  loop.body = {advance, guard, user_body};
  loop.loop_body_start = 2;
  initializer.push_back(loop);
  Statement result; result.kind = "block"; result.body = initializer;
  return result;
}
Statement lower_for_decision(std::vector<Statement> initializer, std::vector<Statement> decision,
                             Expression condition, std::vector<Statement> update,
                             std::vector<Statement> body, std::size_t ordinal) {
  Statement loop; loop.kind = "while";
  if (update.empty()) {
    loop.value = std::move(condition);
    loop.body = std::move(body);
    return lower_scoped_initializer(std::move(initializer),
        lower_while_decision(std::move(loop), std::move(decision)));
  }
  const auto once = "$for_body_once_" + std::to_string(ordinal);
  Statement flag; flag.kind = "let"; flag.name = once; flag.type = "bool";
  flag.value = Expression{"boolean", "true", {}};
  Statement clear; clear.kind = "assign"; clear.name = once;
  clear.value = Expression{"boolean", "false", {}};
  Statement user_body; user_body.kind = "block"; user_body.body = std::move(body);
  Statement once_loop; once_loop.kind = "while"; once_loop.for_decision_body = true;
  once_loop.value = Expression{"name", once, {}};
  once_loop.body.push_back(std::move(clear));
  once_loop.body.push_back(std::move(user_body));
  Statement post; post.kind = "block"; post.body = std::move(update);
  Statement stop; stop.kind = "break";
  Statement test; test.kind = "if"; test.value = std::move(condition);
  test.body.push_back(std::move(flag));
  test.body.push_back(std::move(once_loop));
  test.body.push_back(std::move(post));
  test.alternative.push_back(std::move(stop));
  decision.push_back(std::move(test));
  loop.value = Expression{"boolean", "true", {}};
  loop.body = std::move(decision);
  return lower_scoped_initializer(std::move(initializer), std::move(loop));
}
}

// @spatial
// @initcheck
