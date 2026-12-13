// @koichiro file
// @spatial file
// @initcheck file
// @refcheck file
#include <cstdio>
#include <cstdint>

struct Ticket {
  std::int64_t id;
  explicit Ticket(std::int64_t n) : id(n) { std::puts("open"); }
  Ticket(const Ticket&) = delete;
  Ticket& operator=(const Ticket&) = delete;
  ~Ticket() noexcept {
    std::puts(id == 0 ? "outer" : id == 1 ? "inner" : id == 2 ? "changed" : "loop");
  }
};

static std::int64_t evaluate(std::int64_t n) {
  try {
    const Ticket first(0);
    {
      Ticket second(1);
      if (n < 0) return n;
      ++second.id;
      if (n == 0) throw std::int64_t{7};
    }
    for (int i = 0; i < 4; ++i) {
      const Ticket step(i + 3);
      if (i == 1) continue;
      if (i == n) break;
      std::puts("body");
    }
    return first.id + n;
  } catch (std::int64_t code) {
    std::puts("caught");
    return code;
  }
}
