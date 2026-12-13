// @koichiro file
#include <cstdint>
#include <future>

struct Packet { std::int64_t key, score; };
using Job = std::shared_future<Packet>;

static Job start(std::int64_t x) {
  return std::async(std::launch::async, [x] { return Packet{x % 4, x * 2 + 1}; }).share();
}

static Job choose(const Job& job, std::int64_t key) {
  if (key == job.get().key) return job;
  if (key == 3) return start(key);
  return {};
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  const auto original = start(x);
  auto current = choose(original, static_cast<std::int64_t>(bits >> 62));
  std::int64_t total = 0;
  for (int i = 0; current.valid() && i < 3; ++i) {
    const auto saved = current;
    switch (current.get().key) {
      case 0:
        current = start(x + 1);
        total += saved.get().score;
        continue;
      case 1:
        current = {};
        [[fallthrough]];
      case 2:
        total += current.valid() ? 20 : 10;
        break;
      default:
        current = original;
    }
    total += saved.get().score;
  }
  while (current.valid()) {
    const auto alias = current;
    current = {};
    total += alias.get().score;
  }
  do {
    current = original;
    total += current.get().score;
    current = {};
  } while (current.valid());
  return total * 100 + original.get().score;
}
