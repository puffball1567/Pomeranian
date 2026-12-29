// @koichiro file
// @spatial file
// @initcheck file
// @refcheck file
#include <cstdint>
#include <cstdio>

static std::int64_t argument(std::int64_t value) { std::puts("argument"); return value; }
static std::int64_t offset(std::int64_t value) { std::puts("default argument"); return value + 1; }
static std::int64_t initial_value(std::int64_t id) { std::puts("field default"); return id * 2; }

struct Identified {
  const std::int64_t id;
  explicit Identified(std::int64_t value) : id(value) { std::puts("base body"); }
  ~Identified() noexcept { std::puts("base cleanup"); }
};

struct Counter : Identified {
  std::int64_t value = initial_value(id);
  Counter(std::int64_t key, std::int64_t adjustment) : Identified(key) {
    std::puts("primary body");
    value += adjustment;
  }
  explicit Counter(std::int64_t key) : Counter(key, offset(key)) {}
  explicit Counter(bool flag) : Counter(argument(flag ? 4 : -4)) {
    std::puts("boolean body");
    value += 3;
  }
  Counter() : Counter(true) {
    std::puts("zero parameter body");
    value += 5;
  }
  std::int64_t total() const { return id + value; }
  ~Counter() noexcept { std::puts("counter cleanup"); }
};

struct Adjustment { std::int64_t n; };

struct Adjusted {
  const std::int64_t base;
  std::int64_t value;
  explicit Adjusted(std::int64_t n) : base(n), value(n) {}
  explicit Adjusted(Adjustment n) : Adjusted(n.n) { value += 1; }
};

static std::int64_t evaluate(std::int64_t n) {
  const auto adjustment = Adjusted(Adjustment{n}).value;
  if (n < 0) {
    const Counter counter(n);
    return counter.total() + adjustment;
  }
  if (n == 0) {
    const Counter counter;
    return counter.total() + adjustment;
  }
  const Counter counter(n % 2 == 0);
  return counter.total() + adjustment;
}
