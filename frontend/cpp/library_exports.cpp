// @koichiro
#include "library_exports.hpp"
#include "syntax.hpp"
#include "scalar_types.hpp"
#include "floating_point.hpp"
#include "records.hpp"
#include "native_structs.hpp"
#include "arrays.hpp"
#include "function_types.hpp"
#include <set>
#include <stdexcept>

namespace source_frontend {
namespace {
bool portable_public_name(const std::string& name);
// A C ABI struct is a nominal native struct, so its C declaration can keep
// the source member order. Structural records are canonicalized by field
// name and have no C ABI layout. KIR repeats these checks.
bool c_abi_struct_type(const std::string& type) {
  if (!native_struct_type(type) || type.find(":align=") != std::string::npos) return false;
  const auto fields = native_struct_fields(type);
  if (fields.empty()) return false;
  for (const auto& [name, declared] : fields) {
    if (!portable_public_name(name) || name == "restrict") return false;
    auto field = declared;
    while (!array_element(field).empty()) field = array_element(field);
    if (field != "bool" && !numeric_type(field) && !c_abi_struct_type(field)) return false;
  }
  return true;
}
bool public_value_type(std::string type, bool c_abi, bool records = true) {
  if (c_abi && type.starts_with("record:"))
    throw std::runtime_error("C ABI record values require a nominal struct type, such as type Packet = struct { ... }");
  if (c_abi) return type == "bool" || numeric_type(type) || c_abi_struct_type(type);
  while (!array_element(type).empty()) type = array_element(type);
  if (is_function_type(type)) {
    const auto shape = function_shape(type);
    if (shape.result != "void" && !public_value_type(shape.result, false, false)) return false;
    for (const auto& parameter : shape.parameters)
      if (!public_value_type(parameter, false, false)) return false;
    return true;
  }
  if (record_type_name(type)) {
    if (!records) return false;
    for (const auto& field : record_fields(type))
      if (!portable_public_name(field.first) || !public_value_type(field.second, false)) return false;
    return true;
  }
  return type == "bool" || numeric_type(type) || type == "string";
}
bool portable_public_name(const std::string& name) {
  const std::string reserved = " alignas alignof and and_eq asm atomic_cancel atomic_commit atomic_noexcept auto bitand bitor bool break case catch char char8_t char16_t char32_t class compl concept const consteval constexpr constinit const_cast continue co_await co_return co_yield decltype default delete do double dynamic_cast else enum explicit export extern false float for friend goto if inline int long mutable namespace new noexcept not not_eq nullptr operator or or_eq private protected public reflexpr register reinterpret_cast requires return short signed sizeof static static_assert static_cast struct switch synchronized template this thread_local throw true try typedef typeid typename union unsigned using virtual void volatile wchar_t while xor xor_eq ";
  return record_field_name(name) && name.front() != '_' && name.find("__") == std::string::npos &&
         reserved.find(" " + name + " ") == std::string::npos;
}
bool public_record_type(std::string type) {
  while (!array_element(type).empty()) type = array_element(type);
  return record_type_name(type);
}
}
void check_c_abi_export(const Function& fn) {
  const auto& name = fn.name;
  if (name == "main" || name == "std" || name.rfind("kir_", 0) == 0 || name.rfind("source_fn_", 0) == 0)
    throw std::runtime_error("reserved C ABI export name: " + name);
  if (!portable_public_name(name))
    throw std::runtime_error("invalid portable library name: " + name);
  if (fn.result_type != "void" && !public_value_type(fn.result_type, true))
    throw std::runtime_error("C ABI export result requires a scalar, a nominal struct or void");
  for (const auto& parameter : fn.parameters)
    if (!parameter.cpp_alias.empty() || !public_value_type(parameter.type, true))
      throw std::runtime_error("C ABI export parameter requires a scalar or a nominal struct by value");
}
void check_library_exports(const std::vector<Function>& functions, bool library, bool require_exports) {
  std::set<std::string> names;
  bool has_records = false, uses_types = false;
  for (const auto& fn : functions) if (fn.public_export) {
    if (fn.global_constant) throw std::runtime_error("constant exports require source module loading");
    if (!library) throw std::runtime_error("export requires --library mode");
    auto name = fn.name;
    if (!portable_public_name(name))
      throw std::runtime_error("invalid portable library name: " + name);
    if (name.front() >= 'a' && name.front() <= 'z') name.front() -= 'a' - 'A';
    if (!names.insert(name).second) throw std::runtime_error("conflicting public library name");
    if (fn.c_export) check_c_abi_export(fn);
    else {
      if (fn.result_type != "void" && !public_value_type(fn.result_type, false))
        throw std::runtime_error("public library result requires a supported scalar/string/array/callback/record value or void");
      for (const auto& p : fn.parameters)
        if (!public_value_type(p.type, false)) throw std::runtime_error("public library parameter requires a supported scalar/string/array/callback/record value");
    }
    has_records = has_records || public_record_type(fn.result_type);
    for (const auto& p : fn.parameters) has_records = has_records || public_record_type(p.type);
    uses_types = uses_types || fn.name == "types";
  }
  if (has_records && uses_types) throw std::runtime_error("public record API reserves the types namespace");
  if (library && require_exports && names.empty()) throw std::runtime_error("library requires at least one export");
}
}

// @spatial
// @initcheck
