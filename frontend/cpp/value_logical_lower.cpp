// @koichiro
#include "value_writes.hpp"

namespace source_frontend {
Statement lower_value_logical(Statement update, std::size_t ordinal) {
  Statement block; block.kind = "block";
  Expression read{"name", update.name, {}};
  for (auto& step : update.path) {
    if (!step.field.empty()) {
      read = Expression{"record-field", step.field, {read}};
    } else {
      // Snapshot every nonliteral selector before the guard, including names
      // whose bindings may otherwise be shadowed by nested lowered blocks.
      if (step.index.kind != "literal" && step.index.kind != "boolean") {
        Statement stage; stage.kind = "const";
        stage.name = "$value_logical_index_" + std::to_string(ordinal) + "_" + std::to_string(block.body.size());
        stage.value = step.index; block.body.push_back(stage);
        step.index = Expression{"name", stage.name, {}};
      }
      read = Expression{"array-index", "", {read, step.index}};
    }
  }
  Statement condition; condition.kind = "if";
  condition.value = update.operation == "||" ? Expression{"unary", "!", {read}} : read;
  if (update.operation == "??")
    condition.value = Expression{"binary", "==", {read, Expression{"function-nil", "", {}}}};
  else {
    Expression operand{"logical-assignment-value", "", {}};
    operand.arguments.push_back(std::move(update.value));
    update.value = std::move(operand);
  }
  update.kind = "value-set"; update.operation.clear();
  condition.body.push_back(update); block.body.push_back(condition);
  return block;
}
}

// @spatial
// @initcheck
