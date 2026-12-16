// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <utility>

using Row = std::array<std::int64_t, 3>;
struct Cell { std::int64_t count; };

static std::int64_t sum(const Row& row) {
  return row[0] + row[1] + row[2];
}

static Row snapshot(const Row& row) {
  return Row{row};
}

static std::int64_t change(Row& row, std::int64_t delta) {
  row[1] += delta;
  return sum(row);
}

static std::int64_t write_row(Row* const row, const Row* const view) {
  (*row)[2] += 4;
  (*row)[0] = (*view)[2];
  return change(*row, (*view)[0]);
}

static std::int64_t replace(Row&& dst, Row src) {
  dst = src;
  return sum(dst);
}

static std::int64_t touch(std::array<Cell, 2>* const cells) {
  (*cells)[1].count += 3;
  Cell& cell = (*cells)[1];
  ++cell.count;
  return (*cells)[1].count;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::array<Row, 2> grid{{{1, x, 3}, {x, 4, static_cast<std::int64_t>(bits & 15)}}};
  auto& matrix = grid;
  Row& row = matrix[1];
  const Row& view = grid[1];
  const auto before = snapshot(row);
  Row* const ptr = &grid[1];
  const auto written = write_row(ptr, &matrix[1]);
  const auto staged = change(row, change(matrix[0], 2));
  const auto seen = sum(view);
  const auto replaced = replace(std::move(grid[1]), matrix[0]);
  std::array<Cell, 2> cells{{{}, {row[1]}}};
  const auto touched = touch(&cells);
  const auto literal = sum({1, 2, 3});
  const auto copy = sum(snapshot(row));
  return sum(before) + written * 3 + staged * 5 + seen * 7 + replaced + touched + cells[1].count + literal + copy;
}
