#pragma once
#include "classes.hpp"

namespace source_frontend {
void prepare_class_inheritance(std::vector<Function>& functions, const ClassModule& module,
                               const std::map<std::string, std::string>& types);
void lower_class_views(std::vector<Function>& functions);
void chain_class_destructors(std::vector<Function>& functions);
}
