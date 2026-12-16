// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <iterator>

struct Frame { std::int64_t grid[2][3][4]; };

// @invalidates()
static std::uint64_t pick(std::int64_t& count, std::uint64_t index) {
  ++count;
  return index;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  auto count = x;
  const Frame frame{};
  const std::int64_t (&grid)[2][3][4] = frame.grid;
  const auto* const row = &grid[1];
  const std::array<std::array<std::int64_t, 3>, 2> values{{{1, 2, 3}, {4, 5, 6}}};
  const auto height = std::ssize(grid);
  const auto i = pick(count, bits % 2);
  if (i >= 2) return 0;
  const auto width = std::ssize(grid[i]);
  const auto j = pick(count, bits % 2);
  if (j >= 2) return 0;
  const std::int64_t (&plane)[3][4] = grid[j];
  const auto k = pick(count, bits % 3);
  if (k >= 3) return 0;
  const auto depth = std::ssize(plane[k]);
  const std::int64_t (&selected)[3][4] = *row;
  const auto pos = pick(count, bits % 3);
  if (pos >= 3) return 0;
  const auto pointed = std::ssize(selected[pos]);
  const auto ordinary = std::ssize(values.at(pick(count, bits % 2)));
  return count + height + width * 2 + depth * 3 + pointed + ordinary;
}
