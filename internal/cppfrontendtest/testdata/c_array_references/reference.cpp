// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>

using Row = std::int64_t[3];
using Grid = Row[2];
struct Cell { std::int64_t count; };
struct Frame { Grid grid; Cell cells[2]; };

// @invalidates()
static std::int64_t change(Row& row, std::int64_t delta) {
  row[1] += delta;
  return row[1];
}

// @invalidates()
static std::int64_t read_slot(const Row* const view, std::uint64_t i) {
  const std::int64_t (&row)[3] = *view;
  if (i < 3) { return row[i]; }
  return 0;
}

// @invalidates()
static std::int64_t edit(Grid* const matrix, const Row& view) {
  (*matrix)[1][2] += 2;
  return change((*matrix)[1], view[2]);
}

// @invalidates()
static std::int64_t touch(Cell (&cells)[2]) {
  cells[1].count += 3;
  return cells[1].count;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  Frame frame{{{1, x, 3}, {x, 4, static_cast<std::int64_t>(bits & 15)}}, {{}, {x}}};
  Grid& grid = frame.grid;
  const Row& view = grid[1];
  Row* const ptr = &frame.grid[1];
  const auto changed = edit(&grid, frame.grid[1]);
  std::int64_t& item = (*ptr)[0];
  item += 5;
  const auto seen = read_slot(ptr, bits % 3);
  const auto touched = touch(frame.cells);
  return changed * 3 + seen * 5 + view[0] + grid[1][2] + frame.grid[1][1] + touched + frame.cells[1].count;
}
