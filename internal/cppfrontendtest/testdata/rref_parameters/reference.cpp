// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
#include <utility>

struct Cell { std::int64_t count; };

static std::int64_t add(std::int64_t&& slot, std::int64_t delta) {
  return slot += delta;
}

static std::int64_t bump(std::int64_t& slot) {
  return ++slot;
}

static Cell forward_cell(Cell&& cell, std::int64_t delta) {
  bump(cell.count);
  add(std::move(cell.count), delta);
  return Cell{cell.count};
}

static std::int64_t inspect(const Cell&& view) {
  return view.count;
}

static std::int64_t pair_values(const std::int64_t& before, std::int64_t&& after) {
  after += 3;
  return before * 5 + after;
}

static std::int64_t narrow(std::int16_t&& value, const bool&& flag) {
  if (flag) { ++value; }
  return value;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::array<Cell, 2> cells{{{x}, {10}}};
  Cell&& alias = std::move(cells[0]);
  const auto step = static_cast<std::int64_t>(bits & 15);
  const auto snapshot = forward_cell(std::move(alias), step);
  auto* const ptr = &cells[0].count;
  const auto observed = pair_values(*ptr, std::move(cells[0].count));
  // Preserve the source's left-to-right evaluation of this value.
  const auto before = *ptr + 2;
  const auto staged = pair_values(before, bump(*ptr));
  const auto fresh = inspect(forward_cell(Cell{x}, step));
  const auto saved = inspect(std::move(snapshot));
  const auto nested = add(std::move(*ptr), add(x + 1, 3));
  const auto small = narrow(static_cast<std::int16_t>(x), bits != 0);
  const auto literal = narrow(2, true);
  return observed + staged * 3 + fresh * 5 + saved + nested + alias.count + small + literal;
}
