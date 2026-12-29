// @koichiro file
// @spatial file
// @initcheck file
// @refcheck file
#include <cstdint>
#include <cstdio>

static std::int64_t base_argument(std::int64_t n) { std::puts("argument"); return n; }
static std::int64_t derived_default(std::int64_t n) { std::puts("default"); return n + 4; }

struct Reading {
  const std::int64_t id;
  std::int64_t delta;
  explicit Reading(std::int64_t n) : id(n), delta(n + 1) { std::puts("base"); }
  explicit Reading(bool flag) : id(flag ? 8 : 4), delta(3) { std::puts("base bool"); }
  virtual std::int64_t score() const { return id + delta; }
  virtual ~Reading() noexcept { std::puts("base cleanup"); }
};

struct Scaled final : Reading {
  const std::int64_t factor = derived_default(id);
  const std::int64_t bonus;
  explicit Scaled(std::int64_t n, std::int64_t b = 5) : Reading(base_argument(n)), bonus(b) {
    std::puts("body");
    delta += bonus;
  }
  explicit Scaled(bool flag) : Reading(flag), bonus(7) { std::puts("body bool"); }
  std::int64_t score() const override { return id + factor + delta + bonus; }
  ~Scaled() noexcept override { std::puts("scaled"); }
};

struct Point {
  std::int64_t x;
  std::int64_t y;
  explicit Point(std::int64_t n) : x(n), y(n + 2) {}
};

struct Adjusted : Point {
  const std::int64_t adjustment = y + 3;
  explicit Adjusted(std::int64_t n) : Point(n) { x += 2; }
};

static std::int64_t evaluate(std::int64_t n) {
  const Adjusted point(n);
  const auto offset = point.x + point.y + point.adjustment;
  if (n < 0) {
    const Scaled item(n);
    const Reading& view = item;
    return view.score() + offset;
  }
  const Scaled item(n == 0);
  const Reading& view = item;
  return view.score() + offset;
}
