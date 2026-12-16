// @koichiro
#include "owned_array_transfer.hpp"
#include "owned_arrays.hpp"
#include "scalar_types.hpp"
#include <stdexcept>
namespace source_frontend {
bool owned_array_transfer_operation(const std::string& op) {
  return op == "dynamic-box-swap-storage" || op == "dynamic-box-transfer-range" || op == "dynamic-box-transfer" || op == "dynamic-box-transfer-all" || op == "dynamic-box-exchange";
}
void check_owned_array_transfer(Expression& value) {
  const bool swap_storage = value.kind == "dynamic-box-swap-storage";
  const auto arity = (swap_storage || value.kind == "dynamic-box-transfer-all") ? 2u
      : value.kind == "dynamic-box-transfer" ? 3u : 4u;
  if (!value.type_arguments.empty() || value.arguments.size() != arity)
    throw std::runtime_error("array Box transfer argument count or type arguments mismatch");
  if (owned_array_payload(value.arguments.at(0).type).empty() || value.arguments.at(0).type != value.arguments.at(1).type)
    throw std::runtime_error("array Box transfer requires two matching Array<Box<T>> values");
  for (std::size_t i = 2; i < value.arguments.size(); ++i)
    if (!integer_type(value.arguments.at(i).type))
      throw std::runtime_error("array Box transfer positions require fixed-width integers");
  value.type = swap_storage ? "void" : "bool";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
