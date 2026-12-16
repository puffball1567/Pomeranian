// @koichiro
#include "class_initialization_effects.hpp"

namespace source_frontend {
namespace {
// Effect-only control stays in its original helper and lexical scopes. No
// loop or switch path can introduce a field that was absent at entry.
struct EffectContext { bool loop = false, selection = false, handled = false; };
bool effects(const std::vector<Statement>& source, const std::set<std::string>& fields,
             std::set<std::string> locals, EffectContext context,
             std::set<std::string>& written) {
  for (const auto& statement : source) {
    if ((statement.kind == "let" || statement.kind == "const") && statement.name != "this") {
      locals.insert(statement.name); continue;
    }
    if (statement.name == "this" && (statement.kind == "value-set" || statement.kind == "value-update") &&
        !statement.path.empty() && fields.count(statement.path.front().field)) {
      written.insert(statement.path.front().field); continue;
    }
    if ((statement.kind == "assign" || statement.kind == "array-set" || statement.kind == "array-update" ||
         statement.kind == "value-set" || statement.kind == "value-update") && locals.count(statement.name)) continue;
    if (statement.kind == "discard" || statement.kind == "class-static-write" || statement.kind == "defer") continue;
    if (statement.kind == "throw" && context.handled) continue;
    if (statement.kind == "break" && (context.loop || context.selection)) continue;
    if (statement.kind == "continue" && context.loop) continue;
    if (statement.kind == "try") {
      auto protected_context = context; protected_context.handled = true;
      auto handler_locals = locals; handler_locals.insert(statement.name);
      if (!effects(statement.body, fields, locals, protected_context, written) ||
          !effects(statement.alternative, fields, handler_locals, context, written)) return false;
      continue;
    }
    if (statement.kind == "switch") {
      auto selected_context = context; selected_context.selection = true;
      for (const auto& branch : statement.cases)
        if (!effects(branch.body, fields, locals, selected_context, written)) return false;
      continue;
    }
    if (statement.kind == "block" || statement.kind == "if" || statement.is_loop()) {
      auto inner_context = context;
      inner_context.loop = context.loop || statement.is_loop();
      if (!effects(statement.body, fields, locals, inner_context, written) ||
          !effects(statement.alternative, fields, locals, inner_context, written)) return false;
      continue;
    }
    return false;
  }
  return true;
}
}
bool constructor_effects(const std::vector<Statement>& body,
                         const std::set<std::string>& fields,
                         const std::set<std::string>& locals,
                         std::set<std::string>& written, bool handled) {
  EffectContext context; context.handled = handled;
  return effects(body, fields, locals, context, written);
}
}

// @koichiro
// @spatial
// @initcheck
