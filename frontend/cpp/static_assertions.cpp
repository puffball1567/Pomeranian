// @koichiro
#include "static_assertions.hpp"
#include "atomic_operations.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
bool constant_expression(const Expression& value) {
  if (value.kind == "literal" || value.kind == "typed-constant" || value.kind == "boolean" || value.kind == "enum-member" ||
      value.kind.rfind("layout-", 0) == 0 || atomic_query(value.kind)) return true;
  if (value.kind != "unary" && value.kind != "binary" && value.kind != "convert" && value.kind != "enum-value") return false;
  if (value.kind == "binary" && (value.text == "/" || value.text == "%" || value.text == "<<" || value.text == ">>")) return false;
  for (const auto& child : value.arguments) if (!constant_expression(child)) return false;
  return true;
}
}
void check_static_assertion(Expression& value) {
  if (value.arguments.size() != 1 || value.arguments.at(0).type != "bool" || !constant_expression(value.arguments.at(0)))
    throw std::runtime_error("staticAssert requires a boolean constant/layout expression without runtime values or calls");
  value.type = "bool"; value.text.clear();
}
}

// @koichiro file-wide ownership checking; no declaration follows this marker.

// @spatial
// @initcheck
