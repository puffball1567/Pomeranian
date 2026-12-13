// @koichiro file
#include "syntax.hpp"

namespace source_frontend {
Statement lower_scoped_initializer(std::vector<Statement> initializer, Statement statement) {
  if (initializer.empty()) return statement;
  initializer.push_back(statement);
  Statement scope; scope.kind = "block"; scope.body = initializer;
  return scope;
}
Statement lower_while_decision(Statement loop, std::vector<Statement> decision) {
  // The decision variable belongs to one iteration, including the final test.
  Statement stop; stop.kind = "break";
  Statement test; test.kind = "if"; test.value = std::move(loop.value);
  test.body = std::move(loop.body);
  test.alternative.push_back(std::move(stop));
  decision.push_back(std::move(test));
  loop.value = Expression{"boolean", "true", {}};
  loop.body = std::move(decision);
  return loop;
}
}

// @spatial
// @initcheck
