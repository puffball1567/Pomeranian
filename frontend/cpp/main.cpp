// @koichiro
#include "integer_literals.hpp"
#include "syntax.hpp"
#include "source_modules.hpp"
#include <algorithm>
#include <iostream>
#include <fstream>
#include <stdexcept>

namespace {
std::string executable_entry(const std::vector<source_frontend::Function>& functions) {
  const auto has_function = [&](const std::string& name) {
    return std::ranges::any_of(functions, [&](const auto& fn) {
      return fn.name == name && !fn.global_constant;
    });
  };
  if (!has_function("result") && has_function("main")) return "main";
  return "result";
}
}

// @counted_by(argv: argc)
int main(int argc, char** argv) {
  try {
    bool library = false;
    bool dependencies = false;
    bool cpp_imports = false;
    bool check_buffer = false;
    bool source_locations = false;
    unsigned pointer_bits = 0;
    std::string data_model;
    std::string prelude_path;
    std::string source_path, module_root;
    source_frontend::SourcePackages packages;
    for (int i = 1; i >= 1 && i < argc; ++i) {
      const std::string arg = argv[i];
      if (arg == "--version" && argc == 2) {
        std::cout << "pomeranian-frontend protocol 1\n";
        return std::cout ? 0 : 1;
      }
      if (arg == "--library" && !library) library = true;
      else if (arg == "--check-buffer" && !check_buffer) check_buffer = true;
      else if (arg == "--source-locations" && !source_locations) source_locations = true;
      else if (arg == "--dependencies" && !dependencies) dependencies = true;
      else if (arg == "--cpp-imports" && !cpp_imports) cpp_imports = true;
      else if (arg == "--source-file" && source_path.empty() && argc >= 2 && i < argc - 1) source_path = argv[++i];
      else if (arg == "--module-root" && module_root.empty() && argc >= 2 && i < argc - 1) module_root = argv[++i];
      else if (arg == "--source-package" && argc >= 4 && i < argc - 3) {
        const std::string name = argv[++i];
        const std::string root = argv[++i];
        const std::string entry = argv[++i];
        if (!packages.emplace(std::pair<std::string, std::string>{"", name},
                              source_frontend::SourcePackage{root, entry, name}).second)
          throw std::runtime_error("duplicate source package: " + name);
      }
      else if (arg == "--source-package-edge" && argc >= 6 && i < argc - 5) {
        const std::string importer = argv[++i];
        const std::string name = argv[++i];
        const std::string scope = argv[++i];
        const std::string root = argv[++i];
        const std::string entry = argv[++i];
        if (!packages.emplace(std::pair{importer, name},
                              source_frontend::SourcePackage{root, entry, scope}).second)
          throw std::runtime_error("duplicate source package dependency: " + name);
      }
      else if (arg == "--cpp-prelude" && prelude_path.empty() && argc >= 2 && i < argc - 1) prelude_path = argv[++i];
      else if (arg == "--pointer-bits" && pointer_bits == 0 && argc >= 2 && i < argc - 1) {
        const std::string width = argv[++i];
        if (width != "32" && width != "64") throw std::runtime_error("pointer width must be 32 or 64");
        pointer_bits = width == "32" ? 32 : 64;
      } else if (arg == "--data-model" && data_model.empty() && argc >= 2 && i < argc - 1) {
        data_model = argv[++i];
        if (data_model != "ilp32" && data_model != "lp64" && data_model != "llp64") throw std::runtime_error("unsupported C++ data model");
      } else throw std::runtime_error("usage: kir-source [--source-file path] [--module-root directory] [--library] [--pointer-bits 32|64] [--data-model ilp32|lp64|llp64]");
    }
    if (!data_model.empty()) {
      const unsigned expected = data_model == "ilp32" ? 32 : 64;
      if (pointer_bits != 0 && pointer_bits != expected) throw std::runtime_error("data model and pointer width disagree");
      pointer_bits = expected;
    }
    source_frontend::set_integer_literal_data_model(data_model);
    if (!module_root.empty() && source_path.empty()) throw std::runtime_error("module root requires --source-file");
    if (!packages.empty() && source_path.empty()) throw std::runtime_error("source packages require --source-file");
    if (source_locations && (source_path.empty() || dependencies || cpp_imports))
      throw std::runtime_error("--source-locations requires a source file");
    if (check_buffer && (!source_path.empty() || library || dependencies || cpp_imports || !prelude_path.empty()))
      throw std::runtime_error("--check-buffer requires source on standard input");
    if (dependencies && (source_path.empty() || library || pointer_bits != 0 || !data_model.empty()))
      throw std::runtime_error("--dependencies requires a source file and the default data model");
    if (cpp_imports) {
      if (dependencies || source_path.empty() || !prelude_path.empty())
        throw std::runtime_error("--cpp-imports requires a source file");
      std::cout << source_frontend::source_cpp_imports(source_path, module_root, packages);
      return std::cout ? 0 : 1;
    }
    std::string source, line;
    while (source_path.empty() && std::getline(std::cin, line)) {
      if (source.size() + line.size() + 1 > 1024 * 1024) throw std::runtime_error("source exceeds 1 MiB limit");
      source += line; source += '\n';
    }
    if (std::cin.bad()) throw std::runtime_error("source read failed");
    source_frontend::CPPBindings bindings;
    if (!prelude_path.empty()) {
      std::ifstream file(prelude_path);
      if (!file) throw std::runtime_error("cannot open C++ binding prelude");
      std::string prelude;
      while (std::getline(file, line)) {
        if (prelude.size() + line.size() + 1 > 8 * 1024 * 1024) throw std::runtime_error("C++ binding prelude exceeds 8 MiB");
        prelude += line; prelude += '\n';
      }
      if (file.bad()) throw std::runtime_error("C++ binding prelude read failed");
      bindings = source_frontend::parse_cpp_bindings(source_frontend::lex(prelude), pointer_bits, data_model);
    }
    if (dependencies) {
      std::cout << source_frontend::source_dependencies(source_path, module_root, bindings, packages);
      return std::cout ? 0 : 1;
    }
    auto functions = source_path.empty() ? source_frontend::parse(source_frontend::lex(source), pointer_bits, data_model, bindings) :
        source_frontend::load_source_modules(source_path, module_root, pointer_bits, data_model, bindings,
                                             packages, source_locations);
    if (check_buffer) {
      source_frontend::check_buffer(functions);
      return 0;
    }
    const auto entry = library ? "" : executable_entry(functions);
    const auto output = source_frontend::lower(std::move(functions), entry, pointer_bits, data_model);
    std::cout << output;
    return std::cout ? 0 : 1;
  } catch (const std::exception& error) {
    std::cerr << error.what() << '\n';
    return 1;
  }
}

// @koichiro
// @spatial
// @initcheck
