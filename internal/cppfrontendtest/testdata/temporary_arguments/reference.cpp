// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>
#include <utility>

struct Cell { std::int64_t count; };
struct Frame { Cell cell; Cell cells[2]; };

// @invalidates()
static Frame make_frame(std::int64_t& calls, std::int64_t x) {
  ++calls;
  return {{x + calls}, {{x - calls}, {calls * 3}}};
}

// @invalidates()
static std::int64_t flip(std::int64_t& i) {
  i = 1 - i;
  return i;
}

static std::int64_t read_value(const std::int64_t& value) { return value; }
static std::int64_t change(std::int64_t&& value, std::int64_t delta) {
  value += delta;
  return value;
}

static std::int64_t pair_cells(Cell&& left, const Cell&& right) {
  left.count += right.count;
  return left.count * 3 + right.count;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::int64_t calls = 0;
  auto i = static_cast<std::int64_t>(bits % 2);
  const auto a = read_value(make_frame(calls, x).cell.count);
  // Sequence the side effects independently of C++ argument order.
  const auto index = i;
  if (index < 0 || index >= 2) return 0;
  auto second = make_frame(calls, x);
  const auto delta = flip(i);
  const auto b = change(std::move(second.cells[index].count), delta);
  auto third = make_frame(calls, x);
  const auto selected = flip(i);
  if (selected < 0 || selected >= 2) return 0;
  const auto c = pair_cells(std::move(third.cells[selected]), make_frame(calls, x).cell);
  auto fifth = make_frame(calls, x);
  const auto d = change(std::move(fifth.cell.count), read_value(make_frame(calls, x).cells[1].count));
  return calls * 1000 + a + b * 3 + c * 7 + d * 11 + i;
}
