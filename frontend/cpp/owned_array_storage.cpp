// @koichiro
#include "owned_array_storage.hpp"
#include "owned_arrays.hpp"
#include "scalar_types.hpp"
#include <stdexcept>
namespace source_frontend {
bool owned_array_storage_operation(const std::string& op) {
  return op == "dynamic-box-empty" || op == "dynamic-box-reserve" || op == "dynamic-box-capacity";
}
void check_owned_array_storage(Expression& value) {
  const bool reserve = value.kind == "dynamic-box-reserve";
  if (!value.type_arguments.empty() || value.arguments.size() != (reserve ? 2u : 1u))
    throw std::runtime_error("array Box storage argument count or type arguments mismatch");
  if (owned_array_payload(value.arguments.at(0).type).empty() ||
      (reserve && !integer_type(value.arguments.at(1).type)))
    throw std::runtime_error("array Box storage requires Array<Box<T>> and an integer capacity when reserving");
  value.type = value.kind == "dynamic-box-capacity" ? "i64" : "bool";
  value.text.clear();
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
