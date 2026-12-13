// @koichiro
#include <bit>
#include <cstdint>
#include <memory>

std::int64_t observe(std::int64_t& calls, std::int64_t value) {
  ++calls;
  return value;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::int64_t calls = 0;
  std::int64_t total = 0;
  auto next = x < 0 ? 0 : x % 9;
  for (auto stride = 1; auto item = observe(calls, next);
       next -= stride, total += item, observe(calls, -1)) {
    const auto local = std::make_unique<std::int64_t>(item);
    if (item == 8) { ++total; continue; }
    switch (item) {
      case 7: total += 2; continue;
      case 6: break;
      default: total += 3;
    }
    if ((item == 5 && x < 12) || (item == 4 && x > 10)) break;
    if (item == 3 && x > 20) return total * 100 + calls;
    if (item == 2) stride = 2;
    item += 20;
    total += *local;
  }
  for (auto i = 2; const auto outer_item = i; --i) {
    bool leave_outer = false;
    for (auto j = 2; const auto inner_item = j; --j) {
      total += outer_item;
      if (inner_item == 1) { leave_outer = true; break; }
    }
    if (leave_outer) {
      if (x % 2 == 0) continue;
      break;
    }
    total += 6;
  }
  for (auto more = true; const auto f = more ? std::bit_cast<double>(bits) : 0.0; more = false) {
    total += 11;
  }
  bool pending = true;
  for (; const bool ready = pending;) {
    pending = false;
    total += ready ? 17 : 99;
    continue;
  }
  return total * 100 + calls;
}
