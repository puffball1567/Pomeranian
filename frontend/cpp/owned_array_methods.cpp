// @koichiro
#include "owned_array_methods.hpp"
#include "owned_arrays.hpp"
#include <map>
#include <stdexcept>
#include <utility>

namespace source_frontend {
bool lower_owned_array_method(Expression& call) {
  if (call.arguments.empty() || owned_array_payload(call.arguments.front().type).empty()) return false;
  static const std::map<std::string, std::string> operations = {
    {"write", "dynamic-box-write"}, {"replace", "dynamic-box-replace"},
    {"push", "dynamic-box-push"}, {"insert", "dynamic-box-insert"},
    {"pop", "dynamic-box-pop"}, {"shift", "dynamic-box-shift"},
    {"removeAt", "dynamic-box-remove"}, {"reserve", "dynamic-box-reserve"},
    {"empty", "dynamic-box-empty"}, {"capacity", "dynamic-box-capacity"}, {"swap", "dynamic-box-swap"},
    {"move", "dynamic-box-move"}, {"clear", "dynamic-box-clear"},
    {"truncate", "dynamic-box-truncate"},
    {"transfer", "dynamic-box-transfer"}, {"transferAll", "dynamic-box-transfer-all"},
    {"transferRange", "dynamic-box-transfer-range"}, {"exchange", "dynamic-box-exchange"}
  };
  const auto found = operations.find(call.text);
  if (found == operations.end()) return false;
  if (!call.type_arguments.empty())
    throw std::runtime_error("builtin owner-array methods do not accept explicit type arguments");
  // swap(other) exchanges buffers. swap(i, j) exchanges two elements.
  call.kind = call.text == "swap" && call.arguments.size() == 2
      ? "dynamic-box-swap-storage" : found->second;
  call.text.clear();
  return true;
}
}
// @koichiro file-wide ownership checking; no declaration follows this marker.
// @spatial
// @initcheck
