// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <cstdint>

struct Cell { std::int64_t count; };
struct Frame { Cell cell; std::uint64_t flags; std::int64_t levels[2]; };

static std::int64_t bump(std::int64_t& count, std::int64_t delta) {
  return count += delta;
}

static std::int64_t update(Cell& cell, const std::int64_t* const observed) {
  cell.count += 2;
  return *observed;
}

static std::int64_t inspect(const Frame* const view) {
  return view->cell.count + view->levels[1];
}

static std::int64_t adjust(Frame* const dst, const Frame& view) {
  dst->flags ^= 3;
  dst->levels[1] += 4;
  ++dst->cell.count;
  const auto first = update(dst->cell, &view.cell.count);
  const auto delta = inspect(dst);
  const auto second = bump(dst->cell.count, delta);
  return first * 3 + second;
}

static void replace_cell(Cell& dst, Cell snapshot) {
  dst = snapshot;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  Frame frame{{x}, bits, {1, 2}};
  Frame& alias = frame;
  Frame* const p = &alias;
  const Frame& view = frame;
  const auto before = frame;
  const auto updated = adjust(p, view);
  const auto live = inspect(&view);
  p->cell.count += 3;
  const auto changed = alias.cell.count;
  replace_cell(alias.cell, before.cell);
  return updated + live * 5 + changed * 7 + frame.cell.count +
         static_cast<std::int64_t>(frame.flags & 7);
}
