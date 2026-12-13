// @koichiro file
// @spatial file
// @initcheck file
#include "local_aliases.hpp"
#include "classes.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend::checking {
namespace {
void check_zero_index(const Expression& index) {
  if (index.kind != "literal" || index.text != "0")
    throw std::runtime_error("CppPtr to one scalar requires the literal index 0");
}
}

void check_local_alias(Statement& s, Scope& scope) {
  if (class_type_name(s.type)) {
    if (s.kind != "const" || s.cpp_alias != "lvalue" || s.value.kind != "name")
      throw std::runtime_error("a base view requires const CppRef and a named local");
    // Check the declared relationship and storage after local symbols resolve.
    s.cpp_alias = "base";
    return;
  }
  if (!native_aggregate_scalar(s.type))
    throw std::runtime_error("native local alias requires a concrete scalar");
  const auto source = scope.find(s.value.text);
  if (source == scope.end() || !source->second.initialized)
    throw std::runtime_error("native local alias requires an initialized local or parameter");
  const auto& root = source->second;
  if (root.cpp_pointer || root.type != s.type)
    throw std::runtime_error("native local alias requires an exact scalar type match");
  auto& binding = scope.at(s.name);
  if (s.cpp_alias == "pointer") {
    if (s.kind != "const") throw std::runtime_error("CppPtr requires a const pointer binding");
    binding.cpp_pointer = true;
    binding.pointee_constant = root.constant;
    s.const_pointee = root.constant;
  } else if (root.constant && !binding.constant) {
    throw std::runtime_error("mutable reference cannot bind to a const value");
  }
}

// The KIR binding denotes the scalar lvalue. Only this checked projection can
// turn a source pointer into a scalar expression. The address cannot escape.
bool check_pointer_read(Expression& e, const Scope& scope) {
  if (e.kind != "array-index" || e.arguments.size() != 2) return false;
  const auto& base = e.arguments.front();
  if (base.kind != "name" || !base.type_arguments.empty()) return false;
  const auto found = scope.find(base.text);
  if (found == scope.end() || !found->second.cpp_pointer) return false;
  check_zero_index(e.arguments.at(1));
  const auto& binding = found->second;
  if (!binding.initialized) throw std::runtime_error("CppPtr used before initialization");
  e = Expression{"name", binding.symbol, {}, binding.type};
  return true;
}

bool lower_pointer_store(Statement& s, const Scope& scope) {
  if (s.kind != "array-set" && s.kind != "array-update") return false;
  const auto found = scope.find(s.name);
  if (found == scope.end() || !found->second.cpp_pointer) return false;
  if (found->second.pointee_constant) throw std::runtime_error("CppPtr points to a const value");
  if (!s.indices.empty()) throw std::runtime_error("CppPtr has only one index");
  check_zero_index(s.index);
  if (s.kind == "array-update") {
    Expression read{"array-index", "", {Expression{"name", s.name, {}}, s.index}};
    Expression update{"binary", s.operation, {}};
    update.arguments.push_back(std::move(read));
    update.arguments.push_back(std::move(s.value));
    s.value = std::move(update);
  }
  s.index = {};
  s.kind = "assign";
  return true;
}
}
