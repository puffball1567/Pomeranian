// @koichiro file
// @spatial file
// @initcheck file
// @refcheck file
#include <cstdint>
#include <cstdio>

struct Reading {
  std::int64_t id;
  explicit Reading(std::int64_t n) : id(n) {}
  virtual std::int64_t score(std::int64_t delta) const { return id + delta; }
  std::int64_t total() const { return score(3) + id; }
  virtual ~Reading() noexcept {
    std::puts(score(0) == id ? "base" : "wrong dispatch");
  }
};

struct Scaled final : Reading {
  std::int64_t factor;
  Scaled(std::int64_t n, std::int64_t scale) : Reading(n), factor(scale) {}
  std::int64_t score(std::int64_t delta) const override { return id * factor + delta; }
  ~Scaled() noexcept override { std::puts(id < 0 ? "negative" : "scaled"); }
};

struct Plain final : Reading {
  using Reading::Reading;
};

static std::int64_t evaluate(std::int64_t n) {
  try {
    Scaled item(n, 3);
    const Reading& view = item;
    const auto before = view.score(2);
    ++item.id;
    if (n < 0) return before + view.total();
    const Plain other(n);
    const Reading& second = other;
    if (n == 0) throw std::int64_t{7};
    return before + view.id + view.score(4) + item.total() + second.total();
  } catch (std::int64_t code) {
    std::puts("caught");
    return code;
  }
}
