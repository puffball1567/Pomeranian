// @koichiro file
// @refcheck file
#include <cstdint>

static std::int64_t update(std::int64_t value) {
  auto* const ptr = &value;
  *ptr += 2;
  return value;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  auto slot = x;
  auto* const first = &slot;
  auto* const other = &slot;
  const auto& frozen = slot;
  const auto* const view = &frozen;
  const auto snapshot = *first;
  *first = x + 4;
  switch (*view % 3) {
    case 0: ++*other; break;
    case 1: slot += 2; break;
    default: *first -= 3;
  }
  for (int i = 0; i < 3; ++i) {
    auto* const local = &slot;
    *local += i;
  }
  auto word = bits;
  auto* const mask = &word;
  *mask ^= 3;
  return update(*other) + *view * 5 + snapshot * 11 + static_cast<std::int64_t>(word & 7);
}
