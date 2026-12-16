// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>
#include <utility>

using Row = std::int64_t[3];
struct Matrix { Row grid[2]; };

// @invalidates()
static Matrix make_matrix(std::int64_t& calls, std::int64_t x) {
  ++calls;
  return {{{x, calls, 3}, {x + calls, 5, 6}}};
}

// @invalidates()
static std::int64_t next(std::int64_t& i) {
  i = 1 - i;
  return i;
}

// @invalidates()
static std::int64_t mix(Row&& left, const Row& right, std::uint64_t column, std::int64_t increment) {
  if (column >= 3) return 0;
  left[column] += right[column] + increment;
  return left[column] * 3 + right[1];
}

static std::int64_t read_row(const Row&& row) { return row[0] + row[1] * 2; }

static std::int64_t edit(Row (&&grid)[2], std::int64_t i, std::uint64_t j) {
  if (i < 0 || i >= 2) return 0;
  const auto other = 1 - i;
  if (other < 0 || other >= 2) return 0;
  return mix(std::move(grid[i]), grid[other], j, 4);
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::int64_t calls = 0;
  auto i = static_cast<std::int64_t>(bits % 2);
  const auto j = bits % 3;
  auto first = make_matrix(calls, x);
  const auto left = i;
  auto second = make_matrix(calls, x);
  const auto right = next(i);
  const auto delta = next(i);
  if (left < 0 || left >= 2 || right < 0 || right >= 2) return 0;
  const auto a = mix(std::move(first.grid[left]), second.grid[right], j, delta);
  const auto b = read_row(make_matrix(calls, x).grid[0]);
  const auto c = edit(make_matrix(calls, x).grid, i, j);
  return calls * 1000 + a + b * 5 + c * 7 + i;
}
