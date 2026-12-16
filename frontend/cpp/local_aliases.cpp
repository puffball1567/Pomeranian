// @koichiro file
// @spatial file
// @initcheck file
#include "local_aliases.hpp"
#include "classes.hpp"
#include "arrays.hpp"
#include "scalar_types.hpp"
#include "native_structs.hpp"
#include <stdexcept>

namespace source_frontend::checking {
namespace {
bool alias_type(const std::string& type) {
  auto leaf = type;
  while (leaf.starts_with("array:")) leaf = array_element(leaf);
  return native_aggregate_scalar(leaf) || native_struct_type(leaf);
}

// A local becomes a pointer only after its initializer has been checked.
// A subsequent delete marks the binding unavailable in this scope.
void check_pointer_lifetime(const Binding& binding, const std::string& name) {
  if (binding.cpp_pointer && !binding.initialized)
    throw std::runtime_error("CppPtr used after delete: " + name);
}

void check_zero_index(const Expression& index) {
  if (index.kind != "literal" || index.text != "0")
    throw std::runtime_error("CppPtr to one object requires the literal index 0");
}
}

bool has_alias_parameters(const std::vector<Parameter>& parameters) {
  for (const auto& parameter : parameters) if (!parameter.cpp_alias.empty()) return true;
  return false;
}

void check_alias_signature(const Function& fn) {
  if (!has_alias_parameters(fn.parameters)) return;
  if (!fn.named_function || fn.class_member || fn.value_method || fn.public_export || fn.c_export ||
      !fn.foreign_cpp.empty() || fn.rest_parameter || !fn.type_parameters.empty() ||
      (fn.result_type != "void" && !alias_type(fn.result_type)))
    throw std::runtime_error("native references and pointers require a private function with a supported value result");
  for (const auto& parameter : fn.parameters) {
    if (parameter.cpp_alias.find("c-array-") != std::string::npos && !native_inline_array_type(parameter.type))
      throw std::runtime_error("C array aliases require nonempty fixed array dimensions");
    if (!parameter.default_value.kind.empty() || !alias_type(parameter.type))
      throw std::runtime_error("native alias parameters require fixed signatures over scalars, native structs or fixed arrays");
  }
}

void bind_alias_parameter(const Parameter& parameter, Binding& binding) {
  const auto& mode = parameter.cpp_alias;
  if (mode.empty()) return;
  binding.cpp_pointer = mode.ends_with("pointer");
  binding.c_array = mode.find("c-array-") != std::string::npos;
  binding.pointee_constant = binding.cpp_pointer && mode.starts_with("const-");
  binding.constant = binding.cpp_pointer || mode.starts_with("const-");
}

namespace {
struct AliasStorage {
  Expression value;
  bool read_only;
};

AliasStorage resolve_storage(const Expression& operand, const Scope& scope, bool forwarding,
                             bool c_array, const AliasIndexCheck& check_index) {
  // Only fixed arrays retain stable element addresses. Check their indices
  // in path order after removing any single-pointee pointer projection.
  const Expression* root = &operand;
  std::vector<const Expression*> path;
  while (!forwarding && root->type_arguments.empty() &&
         ((root->kind == "record-field" && root->arguments.size() == 1) ||
          (root->kind == "array-index" && root->arguments.size() == 2))) {
    path.push_back(root);
    root = &root->arguments.front();
  }
  if (root->kind != "name" || !root->type_arguments.empty())
    throw std::runtime_error("native alias requires named storage");
  const auto found = scope.find(root->text);
  if (found != scope.end()) check_pointer_lifetime(found->second, root->text);
  if (found == scope.end() || !found->second.initialized)
    throw std::runtime_error("native alias requires initialized storage");
  const auto& binding = found->second;
  if (binding.cpp_pointer && !forwarding) {
    if (path.empty() || path.back()->kind != "array-index")
      throw std::runtime_error("CppPtr requires an explicit [0] access");
    check_zero_index(path.back()->arguments.at(1));
    path.pop_back();
  } else if (forwarding && !binding.cpp_pointer) {
    throw std::runtime_error("CppPtr forwarding requires a pointer");
  }
  Expression storage{"name", binding.symbol, {}, binding.type};
  while (!path.empty()) {
    const auto& step = *path.back();
    path.pop_back();
    if (step.kind == "array-index") {
      if (!storage.type.starts_with("array:") || storage.type.starts_with("array:0:"))
        throw std::runtime_error("native aliases require an index into a nonempty fixed array");
      auto index = step.arguments.at(1);
      check_index(index);
      check_array_index(storage.type, index);
      const auto type = array_element(storage.type);
      Expression element{"array-index", "", {}, type};
      element.arguments.push_back(std::move(storage));
      element.arguments.push_back(std::move(index));
      lower_native_struct_array_read(element);
      storage = std::move(element);
      continue;
    }
    if (!native_struct_type(storage.type))
      throw std::runtime_error("native alias member requires a native struct");
    const auto type = native_struct_field(storage.type, step.text);
    storage = Expression{"native-struct-read", step.text, {std::move(storage)}, type};
  }
  // Fully indexed elements use their ordinary leaf type. An array or
  // remaining row retains its representation even through another alias.
  const bool raw = storage.type.starts_with("array:") &&
      (lower_native_array_reference(storage) || binding.c_array);
  if (raw != c_array)
    throw std::runtime_error("native inline array requires an exact type match with CArrayRef or CArrayPtr");
  return {std::move(storage), binding.cpp_pointer ? binding.pointee_constant : binding.constant};
}
}

// Resolve the storage before ordinary argument conversion can turn it into
// a temporary. A pointer argument transports the same single pointee.
void check_alias_argument(Expression& value, const Parameter& parameter, const Scope& scope,
                          const AliasIndexCheck& check_index) {
  const auto& mode = parameter.cpp_alias;
  const bool pointer = mode.ends_with("pointer");
  const bool rvalue = mode.ends_with("rvalue");
  const bool writable = !mode.starts_with("const-");
  const bool moved = value.kind == "call" && value.text == "move" &&
      value.arguments.size() == 1 && value.type_arguments.empty();
  if (rvalue && !moved)
    throw std::runtime_error(mode.find("c-array-") != std::string::npos
        ? "CArrayRRef requires move(storage) for a named argument"
        : "CppRRef requires move(storage) for a named argument");
  const bool address = pointer && value.kind == "call" && value.text == "addressOf" &&
      value.arguments.size() == 1 && value.type_arguments.empty();
  auto storage = resolve_storage((address || rvalue) ? value.arguments.front() : value,
                                 scope, pointer && !address, mode.find("c-array-") != std::string::npos, check_index);
  if (writable && storage.read_only)
    throw std::runtime_error("mutable native alias argument requires writable storage");
  if (parameter.type != storage.value.type)
    throw std::runtime_error("native alias argument requires an exact type match");
  value = std::move(storage.value);
}

void check_local_alias(Statement& s, Scope& scope, const AliasExpressionCheck& check) {
  if (class_type_name(s.type)) {
    if (s.kind != "const" || s.cpp_alias != "lvalue" || s.value.kind != "name")
      throw std::runtime_error("a base view requires const CppRef and a named local");
    // Check the declared relationship and storage after local symbols resolve.
    s.cpp_alias = "base";
    return;
  }
  if (s.cpp_alias == "new-pointer") {
    if (s.kind != "const" || !native_aggregate_scalar(s.type))
      throw std::runtime_error("new requires a const CppPtr binding to a scalar");
    check(s.value, s.type);
    scope.at(s.name).cpp_pointer = true;
    return;
  }
  if (!alias_type(s.type))
    throw std::runtime_error("native local alias requires a scalar, native struct or fixed array");
  const bool c_array = s.cpp_alias.starts_with("c-array-");
  if (c_array && !native_inline_array_type(s.type))
    throw std::runtime_error("C array aliases require nonempty fixed array dimensions");
  if (check_local_temporary(s, check)) {
    scope.at(s.name).c_array = c_array;
    return;
  }
  auto storage = resolve_storage(s.value, scope, false, c_array,
      [&](Expression& index) { check(index, ""); });
  if (storage.value.type != s.type)
    throw std::runtime_error("native local alias requires an exact type match");
  s.value = std::move(storage.value);
  auto& binding = scope.at(s.name);
  binding.c_array = c_array;
  if (s.cpp_alias.ends_with("pointer")) {
    if (s.kind != "const") throw std::runtime_error("CppPtr requires a const pointer binding");
    binding.cpp_pointer = true;
    binding.pointee_constant = storage.read_only;
    s.const_pointee = storage.read_only;
  } else if (storage.read_only && !binding.constant) {
    throw std::runtime_error("mutable reference cannot bind to a const value");
  }
}

// The KIR binding denotes the underlying lvalue. Only this checked projection can
// turn a source pointer into a value expression. The address cannot escape.
bool check_pointer_read(Expression& e, const Scope& scope) {
  if (e.kind != "array-index" || e.arguments.size() != 2) return false;
  const auto& base = e.arguments.front();
  if (base.kind != "name" || !base.type_arguments.empty()) return false;
  const auto found = scope.find(base.text);
  if (found == scope.end() || !found->second.cpp_pointer) return false;
  check_zero_index(e.arguments.at(1));
  const auto& binding = found->second;
  check_pointer_lifetime(binding, base.text);
  e = Expression{"name", binding.symbol, {}, binding.type};
  return true;
}

bool lower_pointer_store(Statement& s, const Scope& scope) {
  const bool member = s.kind == "value-set" || s.kind == "value-update";
  if (!member && s.kind != "array-set" && s.kind != "array-update") return false;
  const auto found = scope.find(s.name);
  if (found == scope.end() || !found->second.cpp_pointer) return false;
  check_pointer_lifetime(found->second, s.name);
  if (found->second.pointee_constant) throw std::runtime_error("CppPtr points to a const value");
  if (member) {
    if ((!native_struct_type(found->second.type) && !native_struct_array_type(found->second.type)) ||
        s.path.size() < 2 || !s.path.front().field.empty())
      throw std::runtime_error("CppPtr member writes require [0] before the field");
    check_zero_index(s.path.front().index);
    s.path.erase(s.path.begin());
    return true;
  }
  check_zero_index(s.index);
  if (!s.indices.empty()) {
    if (!found->second.type.starts_with("array:"))
      throw std::runtime_error("CppPtr has only one index");
    // Remove just the pointer projection. Array checking handles the
    // remaining dimensions and preserves their ordinary update semantics.
    s.index = std::move(s.indices.front());
    s.indices.erase(s.indices.begin());
    return true;
  }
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
