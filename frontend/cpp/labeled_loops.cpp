// @koichiro file
#include "syntax.hpp"
#include <set>
#include <stdexcept>

namespace source_frontend {
namespace {
struct Frame { std::string label; std::size_t id; bool loop; bool decision_body; };
using Escapes = std::set<std::size_t>;
constexpr const char* signal_name = "$labeled_jump";

Statement signal_assignment(std::size_t value) {
  Statement s; s.kind = "assign"; s.name = signal_name;
  s.value = Expression{"literal", std::to_string(value), {}};
  return s;
}

std::size_t jump_target(const Statement& jump, const std::vector<Frame>& stack) {
  if (jump.label.empty()) {
    // A break at the top of a decision body leaves the enclosing for loop.
    if (jump.kind == "break" && stack.size() >= 2 && stack.back().decision_body)
      return stack.at(stack.size() - 2).id;
    return 0;
  }
  for (std::size_t i = 0; i < stack.size(); ++i) {
    if (stack.at(i).label != jump.label) continue;
    // A labeled continue targeting a for decision reaches its update.
    if (jump.kind == "continue" && i + 1 < stack.size() && stack.at(i + 1).decision_body)
      return stack.at(i + 1).id;
    return stack.at(i).id;
  }
  throw std::runtime_error("unknown enclosing loop label: " + jump.label);
}

class LoopLowering {
  std::size_t next_id = 1, labels = 0, routes = 0;
  bool uses_signal = false;

  bool direct(const std::vector<Frame>& stack, std::size_t code) const {
    if (code % 2 == 0) return !stack.empty() && stack.back().id == code / 2;
    for (auto i = stack.size(); i > 0; --i)
      if (stack.at(i - 1).loop) return stack.at(i - 1).id == code / 2;
    return false;
  }

  Escapes block(std::vector<Statement>& body, const std::vector<Frame>& stack) {
    Escapes outgoing;
    std::vector<Statement> lowered;
    for (auto& s : body) {
      const auto target = (s.kind == "break" || s.kind == "continue") ? jump_target(s, stack) : 0;
      if (target != 0) {
        const auto code = 2 * target + (s.kind == "continue" ? 1 : 0);
        s.label.clear();
        if (!direct(stack, code)) {
          uses_signal = true;
          Statement jump; jump.kind = "break";
          s = Statement{}; s.kind = "block"; s.body = {signal_assignment(code), jump};
          outgoing.insert(code);
        }
        lowered.push_back(std::move(s)); continue;
      }
      const bool boundary = s.kind == "while" || s.kind == "switch";
      auto inner = stack;
      if (boundary) {
        if (!s.label.empty()) {
          if (++labels > 256) throw std::runtime_error("function exceeds 256 loop labels");
          for (const auto& frame : stack)
            if (frame.label == s.label) throw std::runtime_error("duplicate active loop label: " + s.label);
        }
        inner.push_back(Frame{s.label, next_id++, s.kind == "while", s.for_decision_body});
        s.label.clear();
      }
      auto escapes = block(s.body, inner);
      const auto alternative = block(s.alternative, inner);
      escapes.insert(alternative.begin(), alternative.end());
      for (auto& c : s.cases) {
        const auto branch = block(c.body, inner);
        escapes.insert(branch.begin(), branch.end());
      }
      lowered.push_back(std::move(s));
      if (!boundary) {
        outgoing.insert(escapes.begin(), escapes.end()); continue;
      }
      // A pending jump has just left this loop/switch using ordinary break.
      // Route it at the next enclosing boundary, preserving normal lexical
      // destruction. No jump can enter a scope or cross a function boundary.
      for (const auto code : escapes) {
        if (stack.empty()) throw std::runtime_error("labeled jump escaped its function");
        if (++routes > 4096) throw std::runtime_error("function exceeds 4096 labeled jump routes");
        Statement route; route.kind = "if";
        route.value = Expression{"binary", "==", {Expression{"name", signal_name, {}}, Expression{"literal", std::to_string(code), {}}}};
        const bool consume = direct(stack, code);
        if (consume) route.body.push_back(signal_assignment(0));
        Statement jump; jump.kind = consume && code % 2 != 0 ? "continue" : "break";
        route.body.push_back(jump); lowered.push_back(std::move(route));
        if (!consume) outgoing.insert(code);
      }
    }
    body = std::move(lowered);
    return outgoing;
  }
public:
  void run(std::vector<Statement>& body) {
    if (!block(body, {}).empty()) throw std::runtime_error("labeled jump escaped its function");
    if (uses_signal) {
      auto signal = signal_assignment(0); signal.kind = "let"; signal.type = "i64";
      body.insert(body.begin(), std::move(signal));
    }
  }
};
}

void label_loop(Statement& s, const std::string& label) {
  // for/do/for-of already lower to a block ending in their controlling while.
  if (s.kind == "block" && !s.body.empty()) { label_loop(s.body.back(), label); return; }
  if (s.kind != "while") throw std::runtime_error("label requires a loop");
  s.label = label;
}

void lower_labeled_loops(std::vector<Function>& functions) {
  for (auto& fn : functions) LoopLowering{}.run(fn.body);
}
}

// @spatial
// @initcheck
