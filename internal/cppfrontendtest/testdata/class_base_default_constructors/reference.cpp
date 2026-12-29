// @koichiro file
// @spatial file
// @initcheck file
// @refcheck file
#include <cstdint>
#include <cstdio>

static std::int64_t tag(std::int64_t n) { std::puts("derived default"); return n; }

struct Base {
  const std::int64_t id;
  Base(std::int64_t seed = 7) : id(seed) { std::puts("base default"); }
  explicit Base(bool flag) : id(flag ? 1 : 2) { std::puts("base explicit"); }
  ~Base() noexcept { std::puts("base cleanup"); }
};

// An aggregate with a base ([dcl.init.aggr]): Implicit{{}, first} value-
// initializes the base with its default constructor before the members.
struct Implicit : Base {
  std::int64_t first;
  std::int64_t extra = tag(id + first);
};

// A base omitted from the mem-initializer list is default-initialized
// ([class.base.init]/9).
struct Omitted : Base {
  std::int64_t value = id + 1;
  explicit Omitted(std::int64_t n) { std::puts("omitted body"); value += n; }
  Omitted() : Omitted(3) { std::puts("delegating body"); value *= 2; }
  ~Omitted() noexcept { std::puts("omitted cleanup"); }
};

struct Plain {
  std::int64_t count = tag(11);
};

struct FromPlain : Plain {
  explicit FromPlain(std::int64_t n) { std::puts("plain derived body"); count += n; }
};

static std::int64_t evaluate(std::int64_t n) {
  if (n < -16) {
    const FromPlain p(n);
    const Implicit a{{}, n};
    return p.count + a.id + a.extra;
  }
  if (n < 0) {
    const Implicit a{{}, n, 3};
    return a.id + a.first + a.extra;
  }
  if (n == 0) {
    const Omitted c;
    return c.id + c.value;
  }
  const Omitted c(n);
  return c.id + c.value;
}
