// @koichiro file
// @spatial file
// @initcheck file
// @refcheck file
#include <array>
#include <cstdint>

static std::int64_t evaluate(std::int64_t x, std::uint64_t bits) noexcept {
  std::array<std::array<std::int64_t, 3>, 2> grid{{{x, 3, 5}, {7, x, 9}}};
  const auto row = bits & 1;
  const auto col = (bits >> 1) % 3;
  grid.at(row)[2] ^= x;
  grid[1].at(col) ^= grid.at(row)[2];
  return grid[1].at(col) ^ grid.at(row).at(col) ^ grid[0][2];
}
