// @koichiro
#include "syntax.hpp"

namespace source_frontend {
namespace {
void stage_index(Expression& index, Statement& block, std::size_t ordinal) {
  // Keep literals visible to the ordinary static bounds/type checks.
  if (index.kind == "literal" || index.kind == "boolean") return;
  Statement stage; stage.kind = "const";
  stage.name = "$logical_index_" + std::to_string(ordinal) + "_" + std::to_string(block.body.size());
  stage.value = index;
  block.body.push_back(stage);
  index = Expression{"name", stage.name, {}};
}
}
Statement lower_array_logical(Statement update, std::size_t ordinal) {
  Statement block; block.kind = "block";
  stage_index(update.index, block, ordinal);
  for (auto& index : update.indices) stage_index(index, block, ordinal);
  Expression read{"array-index", "", {Expression{"name", update.name, {}}, update.index}};
  for (const auto& index : update.indices) read = Expression{"array-index", "", {read, index}};
  Statement condition; condition.kind = "if";
  condition.value = update.operation == "||" ? Expression{"unary", "!", {read}} : read;
  if (update.operation == "??") condition.value = Expression{"binary", "==", {read, Expression{"function-nil", "", {}}}};
  else {
    Expression operand{"logical-assignment-value", "", {}};
    operand.arguments.push_back(std::move(update.value));
    update.value = std::move(operand);
  }
  update.kind = "array-set"; update.operation.clear();
  condition.body.push_back(update);
  block.body.push_back(condition);
  return block;
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
