// @koichiro
#include "overload_selection.hpp"
#include "overload_numeric.hpp"
#include <stdexcept>
#include <utility>

namespace source_frontend {
namespace {
struct Candidate {
  std::string target;
  std::vector<ArgumentRank> ranks;
};

// C++ requires one candidate to be no worse for every supplied argument
// and strictly better for at least one. A sum or lexicographic order can
// incorrectly break a tie when two arguments prefer different candidates.
bool better(const Candidate& left, const Candidate& right) {
  bool strict = false;
  for (std::size_t i = 0; i < left.ranks.size(); ++i) {
    if (left.ranks.at(i) > right.ranks.at(i)) return false;
    strict = strict || left.ranks.at(i) < right.ranks.at(i);
  }
  return strict;
}
}

std::string select_fixed_overload(Expression& call,
    const std::vector<std::string>& candidates, std::size_t first_argument,
    const checking::Signatures& signatures, const CheckOverloadArgument& check_argument,
    const std::string& diagnostic_name) {
  if (candidates.empty()) throw std::runtime_error("missing overload candidates");
  // A single candidate still goes through viability and implicit conversion
  // checks ([over.match.viable]); only the final comparison is trivial.
  // A lone function template is left to ordinary generic call checking:
  // its parameter types mention template parameters that are deduced or
  // substituted there ([temp.deduct.call]), so they cannot be ranked here.
  if (candidates.size() == 1 && !signatures.at(candidates.front()).type_parameters.empty())
    return candidates.front();
  std::vector<Candidate> viable;
  for (const auto& target : candidates) {
    const auto& parameters = signatures.at(target).parameters;
    auto required = parameters.size();
    while (required > first_argument && !parameters.at(required - 1).default_value.kind.empty()) --required;
    if (required <= call.arguments.size() && call.arguments.size() <= parameters.size())
      viable.push_back({target, {}});
  }
  if (viable.empty()) throw std::runtime_error(diagnostic_name + " argument count mismatch: " + call.text);
  // Narrow left to right and check each expression exactly once. Agreed
  // formal types supply context; competing types require independent typing.
  for (std::size_t i = first_argument; i < call.arguments.size(); ++i) {
    auto context = signatures.at(viable.front().target).parameters.at(i).type;
    for (const auto& candidate : viable)
      if (context != signatures.at(candidate.target).parameters.at(i).type) { context.clear(); break; }
    auto& argument = call.arguments.at(i);
    check_argument(argument, copy_argument_context(argument, context));
    if (argument.type == "void") throw std::runtime_error("void call cannot be used as an overload argument");
    std::vector<Candidate> remaining;
    for (auto& candidate : viable) {
      const auto rank = overload_rank(argument.type, signatures.at(candidate.target).parameters.at(i));
      if (rank == ArgumentRank::unavailable) continue;
      candidate.ranks.push_back(rank);
      remaining.push_back(std::move(candidate));
    }
    viable = std::move(remaining);
    if (viable.empty()) throw std::runtime_error("no matching " + diagnostic_name + " argument types: " + call.text);
  }
  std::size_t best = 0;
  for (std::size_t i = 1; i < viable.size(); ++i)
    if (better(viable.at(i), viable.at(best))) best = i;
  for (std::size_t i = 0; i < viable.size(); ++i) {
    if (i != best && !better(viable.at(best), viable.at(i)))
      throw std::runtime_error("ambiguous " + diagnostic_name + " call: " + call.text);
  }
  const auto& selected = viable.at(best).target;
  // Ordinary call checking consumes these wrappers instead of resolving
  // renamed locals or expanding already-lowered captures a second time.
  for (std::size_t i = first_argument; i < call.arguments.size(); ++i) {
    auto& argument = call.arguments.at(i);
    const auto& type = signatures.at(selected).parameters.at(i).type;
    Expression checked{"checked-value", "", {}, type};
    checked.arguments.push_back(convert_overload_argument(std::move(argument), type));
    argument = std::move(checked);
  }
  return selected;
}
}

// @spatial
// @initcheck
