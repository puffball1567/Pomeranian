// @koichiro file
// @spatial file
// @initcheck file
// @refcheck file
#include <array>
#include <cstdint>

static std::int64_t shift(std::int64_t x, std::uint64_t bits) noexcept {
  return x >> (bits < 64 ? bits : 63);
}

static std::int64_t evaluate(std::int64_t x, std::uint64_t bits) noexcept {
  std::array<std::int64_t, 3> data{x, x ^ 7, static_cast<std::int8_t>(x)};
  const auto i = bits % 3;
  if (i >= 3) return 0;
  data.at(i) ^= shift(x, bits);
  return data.at(i);
}
