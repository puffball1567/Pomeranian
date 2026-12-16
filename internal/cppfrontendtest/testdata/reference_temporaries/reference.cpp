// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>

struct Cell { std::int64_t count; };
using Row = std::array<std::int64_t, 3>;

static Row make_row(std::int64_t x) {
  return {x, x + 1, x + 2};
}

// @invalidates()
static std::int64_t add(std::int64_t& dst, std::int64_t n) {
  dst += n;
  return dst;
}

static Row copy_row(std::int64_t x) {
  Row&& row = make_row(x);
  row[1] += 5;
  return Row{row};
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  auto input = x;
  const std::int64_t& saved = input + 3;
  std::int64_t&& value = add(input, 2);
  const bool& flag = bits != 0;
  const std::int16_t&& narrow = static_cast<std::int16_t>(x);
  const std::int16_t& literal = 9;
  auto* const ptr = &value;
  const Row& row = copy_row(input);
  std::array<Cell, 2>&& cells = std::array<Cell, 2>{{{input}, {saved}}};
  Cell&& cell = Cell{value};
  input += 10;
  if (flag) { *ptr += 2; }
  cell.count += 4;
  const auto j = bits % 2;
  cells.at(j).count += value;
  std::int64_t extra = 0;
  {
    const std::int64_t& part = add(value, 1);
    extra = part + row[1];
  }
  return saved + input + extra * 3 + value * 5 + cell.count + cells[0].count * 7 + cells[1].count + narrow + literal;
}
