// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>

using Row = std::array<std::int64_t, 3>;

// @invalidates()
static std::int64_t flip(std::int64_t& index) {
  index = 1 - index;
  return index;
}

// @invalidates()
static std::int64_t adjust(std::int64_t& slot, std::int64_t delta) {
  slot += delta + 3;
  return slot;
}

// @invalidates()
static std::int64_t visit(Row* const row, std::uint64_t i) {
  std::int64_t&& item = static_cast<std::int64_t&&>(row->at(i));
  item += 2;
  return item;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::array<Row, 2> grid{{{x, 3, 8}, {7, 11, x + 1}}};
  auto i = static_cast<std::int64_t>(bits & 1);
  const auto j = bits % 3;
  auto& chosen = grid.at(i).at(j);
  const auto before = chosen;
  // Split the operands to fix their evaluation order in C++.
  auto& first = grid.at(i).at(j);
  const auto adjusted = adjust(first, flip(i));
  const auto seen = chosen;
  auto* const ptr = &grid.at(i).at((j + 1) % 3);
  i = 1 - i;
  *ptr += 5;
  const auto visited = visit(&grid.at(flip(i)), j);
  auto& last = grid.at(flip(i)).at(j);
  const auto other = adjust(last, flip(i));
  return before + adjusted * 2 + seen * 3 + visited * 5 + other * 7 + i + grid[0][0] + grid[1][2];
}
