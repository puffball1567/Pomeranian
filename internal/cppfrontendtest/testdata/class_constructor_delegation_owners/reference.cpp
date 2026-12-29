// @koichiro file
#include <cstdint>
#include <cstdio>
#include <memory>

static std::int64_t argument(std::int64_t n) { std::puts("argument"); return n; }
static std::int64_t initial_writes() { std::puts("member default"); return 1; }

// Delegating constructors ([class.base.init]/6) with move-only members.
struct Slot {
  std::unique_ptr<std::int64_t> owner;
  std::unique_ptr<std::int64_t> spare;
  std::int64_t writes = initial_writes();
  Slot(std::int64_t n, std::int64_t step)
      : owner(std::make_unique<std::int64_t>(n)), spare(std::make_unique<std::int64_t>(step)) {
    std::puts("target body");
    writes += step;
  }
  explicit Slot(std::int64_t n) : Slot(argument(n), 2) {
    std::puts("delegating body");
    if (n > 20) {
      writes = 100;
      return;
    }
    *owner = *owner + *spare;
    writes++;
  }
  Slot() : Slot(40) {
    std::puts("outer body");
    *spare = 9;
    writes += 10;
  }
  std::int64_t total() const { return *owner * 1000 + *spare * 100 + writes; }
};

static std::int64_t evaluate(std::int64_t n) {
  if (n == 0) {
    const Slot slot;
    return slot.total();
  }
  const Slot slot(n);
  return slot.total() + n;
}
