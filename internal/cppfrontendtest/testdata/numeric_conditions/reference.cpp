// @koichiro file
#include <bit>
#include <cstdint>
#include <memory>

static std::int64_t take(std::unique_ptr<std::int64_t> p) { return *p; }

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::int64_t calls = 0, total = 0;
  auto observe = [&](std::int64_t value) { ++calls; return value; };
  if (const auto remainder = x % 3; observe(remainder)) {
    total += 1;
  } else if (bits) {
    total += 2;
  }
  if (std::bit_cast<double>(bits)) total += 4;
  if (std::bit_cast<float>(static_cast<std::uint32_t>(bits >> 32))) total += 8;
  if (static_cast<std::int8_t>(x)) total += 16;
  if (static_cast<std::int16_t>(x)) total += 32;
  if (static_cast<std::int32_t>(x)) total += 64;
  if (static_cast<std::uint8_t>(bits)) total += 128;
  if (static_cast<std::uint16_t>(bits)) total += 256;
  if (static_cast<std::uint32_t>(bits)) total += 512;
  if (take(std::make_unique<std::int64_t>(x))) total += 1024;
  const bool literal_flag = 1;
  if (literal_flag) total += 2048;
  const bool remainder_flag = x % 3;
  if (remainder_flag) total += 4096;

  auto n = (x + 32) % 5;
  while (observe(n)) {
    --n;
    if (n == 1) continue;
    total += n;
  }
  for (auto i = 3; observe(i); --i) {
    if (i == 2) continue;
    total += i;
  }
  double remaining = 3.0;
  do {
    remaining -= 1.0;
    if (remaining == 1.0) continue;
    total += 10;
  } while (remaining);
  return total * 100 + calls;
}
