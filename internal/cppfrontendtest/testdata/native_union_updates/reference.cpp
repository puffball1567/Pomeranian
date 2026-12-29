// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>

union alignas(32) Payload {
  std::uint64_t primary;
  std::uint8_t small;
  std::int16_t code;
  bool ready;
};

static std::uint64_t update(std::uint64_t seed) noexcept {
  Payload payload{.primary = seed};
  payload.primary += std::int16_t{5};
  ++payload.primary;
  payload.primary *= 3;
  payload.primary -= 2;
  payload.primary ^= 7;
  payload.primary |= 16;
  payload.primary &= 63;
  payload.primary <<= std::uint8_t{1};
  payload.primary >>= std::uint16_t{1};
  payload.primary /= 3;
  payload.primary %= 13;
  payload.primary--;
  const Payload saved = payload;

  payload.small = 250;
  payload.small += std::int64_t{10};
  const auto small = static_cast<std::uint64_t>(payload.small);
  payload.code = -8;
  --payload.code;
  payload.code += std::uint32_t{2};
  const auto magnitude = static_cast<std::uint64_t>(-static_cast<std::int64_t>(payload.code));
  payload.ready = true;
  if (payload.ready) payload.ready = saved.primary > 0;
  if (!payload.ready) payload.ready = false;
  return saved.primary * 100 + small * 10 + magnitude + (payload.ready ? 1 : 0);
}

extern "C" std::uint64_t referenceUnionUpdates() noexcept {
  return update(4) + update(2);
}

#if __STDC_HOSTED__
#include <iostream>
int main() { std::cout << referenceUnionUpdates() << '\n'; }
#endif
