#pragma once
#include "checking.hpp"

namespace source_frontend::checking {
void infer_local_arrow_result(const std::string& target, Signatures& signatures);
std::string check_inferred_arrow_body(std::vector<Statement>& body, Scope scope,
    Signatures& signatures, const Signature& signature, bool expression_body, const std::string& expected_result,
    bool contextual_result = false);
}
