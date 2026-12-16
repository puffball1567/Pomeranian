// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>
#include <utility>
#include <stdexcept>

using Row = std::int64_t[3];
struct Cell { std::int64_t count; };
struct Packet { Row grid[2]; Cell cells[2][2]; };

// @invalidates()
template <typename T>
static T& pair_at(T (&items)[2], std::uint64_t index) {
  if (index < 2) { return items[index]; }
  throw std::out_of_range("array index");
}

// @invalidates()
template <typename T>
static T& column_at(T (&items)[3], std::uint64_t index) {
  if (index < 3) { return items[index]; }
  throw std::out_of_range("array index");
}

// @invalidates()
static std::int64_t update(Row&& row, std::uint64_t column) {
  auto& elem = column_at(row, column);
  elem += 7;
  return elem;
}

// @invalidates()
static std::int64_t read_row(const Row&& row, std::uint64_t column) {
  return column_at(row, column);
}

// @invalidates()
static std::int64_t change(std::int64_t* const slot) {
  *slot += 4;
  return *slot;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  Packet packet{{{x, 1, 3}, {4, x + 2, 9}}, {{{x}, {5}}, {{8}, {3}}}};
  auto i = bits & 1;
  const auto j = bits % 3;
  Row&& row = std::move(pair_at(packet.grid, i));
  const Row& view = pair_at(packet.grid, i);
  i = 1 - i;
  const auto first = update(std::move(row), j);
  const auto second = update(std::move(pair_at(packet.grid, i)), j);
  const auto seen = read_row(std::move(view), j);
  auto* const p = &packet;
  auto& field = pair_at(pair_at(p->cells, i), bits % 2).count;
  field += 2;
  const auto changed = change(&pair_at(pair_at(packet.cells, i), bits % 2).count);
  Row* const ptr = &pair_at(packet.grid, i);
  return first + second * 3 + seen * 5 + changed * 7 + column_at(*ptr, j) + packet.cells[0][1].count;
}
