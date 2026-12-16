// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>

struct Cell { std::int64_t count; std::uint64_t flags[2]; };
struct Frame { Cell cells[2][2]; };

static std::int64_t add(std::int64_t& dst, std::int64_t delta) {
  return dst += delta;
}

static std::int64_t observe(std::int64_t* const dst, const std::int64_t& view) {
  *dst += 2;
  return view;
}

static std::int64_t update(Frame* const frame, const std::uint64_t* const view) {
  Cell& cell = frame->cells[1][0];
  auto* const bit = &cell.flags[1];
  *bit ^= 5;
  return add(frame->cells[1][0].count, static_cast<std::int64_t>(*view & 15));
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  std::array<std::array<std::int64_t, 2>, 2> values{{{0, 3}, {x, 7}}};
  auto& slot = values[1][0];
  const auto before = slot;
  const auto seen = observe(&values[1][0], values[1][0]);
  const auto delta = add(values[0][1], 1);
  const auto nested = add(values[1][0], delta);
  std::array<Cell, 2> cells{{{1, {}}, {slot, {0, bits}}}};
  std::array<Frame, 2> frames{};
  frames[1].cells[1][0] = cells[1];
  auto* const ptr = &frames[1];
  const auto changed = update(ptr, &frames[1].cells[1][0].flags[1]);
  auto& field = frames[1].cells[1][0].count;
  ++field;
  const auto other = add(cells[1].count, 3);
  return before + seen * 3 + nested * 5 + changed * 7 + ptr->cells[1][0].count + other;
}
