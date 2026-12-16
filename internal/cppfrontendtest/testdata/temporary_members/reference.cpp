// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>

using Row = std::int64_t[3];
struct Cell { std::int64_t count; };
struct Frame { Cell cell; Row grid[2]; Cell cells[2]; };

// @invalidates()
static Frame make_frame(std::int64_t& calls, std::int64_t x) {
  ++calls;
  return {{x + calls}, {{x, 4, calls}, {5, x + 2, 3}}, {{x}, {calls}}};
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::int64_t calls = 0;
  auto i = bits % 2;
  const auto j = bits % 3;
  if (i >= 2 || j >= 3) return 0;
  const std::int64_t& n = make_frame(calls, x).cell.count;
  Cell&& cell = make_frame(calls, x).cells[i];
  std::int64_t (&&selected)[3] = make_frame(calls, x).grid[i];
  std::int64_t& slot = selected[j];
  const Row& view = make_frame(calls, x).grid[0];
  Row&& row = make_frame(calls, x).grid[i];
  const std::int64_t (&grid)[2][3] = make_frame(calls, x).grid;
  i = 1 - i;
  cell.count += 8;
  row[1] += cell.count;
  slot += 3;
  if (i >= 2) return 0;
  return calls * 1000 + n * 7 + slot * 5 + view[2] + row[1] * 3 + grid[i][2] + cell.count;
}
