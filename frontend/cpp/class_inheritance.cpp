// @koichiro file
// @spatial file
// @initcheck file
#include "class_inheritance.hpp"
#include "records.hpp"
#include "scalar_types.hpp"
#include <stdexcept>

namespace source_frontend {
namespace {
using Methods = std::map<std::string, std::size_t>;
Methods instance_methods(const std::vector<Function>& functions, const std::string& type) {
  Methods methods;
  for (std::size_t i = 0; i < functions.size(); ++i) {
    const auto& fn = functions.at(i);
    if (!fn.class_member || !fn.value_method || fn.parameters.empty() || fn.parameters.front().type != type) continue;
    if (fn.class_getter || fn.class_setter || fn.rest_parameter || !fn.type_parameters.empty() ||
        has_default_parameters(fn.parameters) || fn.value_method_name.starts_with("$operator_") ||
        !methods.emplace(fn.value_method_name, i).second)
      throw std::runtime_error("inheritance requires distinct ordinary instance methods");
    for (std::size_t j = 1; j < fn.parameters.size(); ++j)
      if (!native_aggregate_scalar(fn.parameters.at(j).type))
        throw std::runtime_error("inherited method requires scalar arguments");
    if (fn.result_type != "void" && !native_aggregate_scalar(fn.result_type))
      throw std::runtime_error("inherited method requires a scalar or void result");
  }
  return methods;
}

void check_override(const Function& parent, const Function& child) {
  bool match = parent.parameters.size() == child.parameters.size() && parent.result_type == child.result_type;
  for (std::size_t i = 1; match && i < parent.parameters.size(); ++i)
    match = parent.parameters.at(i).type == child.parameters.at(i).type;
  if (!match) throw std::runtime_error("override signature mismatch: " + child.value_method_name);
}

Function specialize_method(Function inherited, const std::string& name,
                           const std::string& type, const std::string& method) {
  inherited.parameters.front().type = type;
  if (method == "$destructor") {
    // Reserve a cleanup site. The base body runs with base dispatch.
    inherited.name = "$class_destructor$" + name;
    inherited.body.clear();
  } else inherited.name = "$class_method_" + name + "$" + method;
  return inherited;
}

bool marked(const std::map<std::string, std::set<std::string>>& marks,
            const std::string& name, const std::string& method) {
  return marks.count(name) && marks.at(name).count(method);
}
}

void prepare_class_inheritance(std::vector<Function>& functions, const ClassModule& module,
                               const std::map<std::string, std::string>& types) {
  for (const auto& [name, names] : module.virtuals) {
    const auto methods = instance_methods(functions, types.at(name));
    for (const auto& method : names)
      if (!methods.count(method)) throw std::runtime_error("virtual requires an instance method: " + method);
  }
  for (const auto& [name, base] : module.bases) {
    const auto& type = types.at(name);
    for (const auto& field : record_fields(type))
      if (!native_aggregate_scalar(field.second))
        throw std::runtime_error("inheritance requires scalar fields");
    const auto parents = instance_methods(functions, types.at(base));
    const auto children = instance_methods(functions, type);
    for (const auto& [method, index] : children) {
      if (method == "$destructor") continue;
      const bool overrides = marked(module.overrides, name, method);
      if (overrides && !marked(module.virtuals, base, method))
        throw std::runtime_error("override requires a virtual base method: " + method);
      if (parents.count(method)) {
        if (!overrides) throw std::runtime_error("inherited method requires explicit override: " + method);
        check_override(functions.at(parents.at(method)), functions.at(index));
      }
    }
    for (auto& fn : functions) {
      if (fn.name != "$class_" + name) continue;
      fn.class_base_type = types.at(base);
      fn.require_koichiro = true;
    }
    // Recheck inherited bodies with the concrete receiver. A virtual call
    // through this inside a nonvirtual base method must reach the override.
    for (const auto& [method, index] : parents) {
      if (children.count(method)) continue;
      for (const auto& field : record_fields(type))
        if (field.first == method) throw std::runtime_error("field hides inherited method: " + method);
      if (functions.size() >= 4096)
        throw std::runtime_error("inherited method expansion limit exceeded");
      functions.push_back(specialize_method(functions.at(index), name, type, method));
    }
  }
}
}
