// @koichiro
#include "arrays.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
void lower_array_spreads(Expression& value) {
  bool spread = false;
  for (const auto& element : value.arguments) spread = spread || element.kind == "array-spread";
  if (!spread) return;
  std::vector<Expression> pieces;
  bool in_segment = false;
  for (auto& element : value.arguments) {
    if (element.kind == "array-spread") {
      in_segment = false;
      if (element.arguments.size() != 1) throw std::runtime_error("array spread requires one source");
      pieces.push_back(std::move(element.arguments.at(0)));
    } else {
      if (!in_segment) pieces.push_back(Expression{"array-new", "", {}, ""});
      in_segment = true;
      pieces.back().arguments.push_back(std::move(element));
    }
  }
  // Concat requires two inputs. The typed empty tail also makes a lone spread
  // an ordinary value-copy operation without re-evaluating its source.
  if (pieces.size() == 1) pieces.push_back(Expression{"array-new", "", {}, ""});
  if (pieces.size() > 64) throw std::runtime_error("array spread exceeds 64 concatenation segments");
  value = Expression{"array-concat", "", std::move(pieces)};
}
}

// @spatial
// @initcheck
