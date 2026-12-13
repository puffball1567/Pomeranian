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
  if (const auto base = x - 1; const auto value = observe(calls, base)) {
    total += base + value;
  } else if (const bool positive = observe(calls, bits == 0 ? 0 : x) > 0) {
    total += positive ? 10 : 90;
  } else {
    total -= value;
  }
  if (const auto f = std::bit_cast<double>(bits)) {
    total += 100;
  }
  if (const auto f = std::bit_cast<float>(static_cast<std::uint32_t>(bits >> 32))) {
    total += 200;
  }
  switch (const auto mod = x % 4; auto mode = observe(calls, mod)) {
    case -1: total += mode; break;
    case 0: mode += 2; [[fallthrough]];
    case 1: total += mode + mod; break;
    default: total -= mode;
  }
  auto remaining = x < 0 ? 0 : x % 7;
  while (auto item = observe(calls, remaining)) {
    --remaining;
    const auto local = std::make_unique<std::int64_t>(item);
    switch (item) {
      case 1: continue;
      case 2: break;
      default: total += item;
    }
    if (item == 4 && x < 10) break;
    if (item == 3 && x > 10) return total * 100 + calls;
    ++item;
    total += *local + item;
  }
  return total * 100 + calls;
}
