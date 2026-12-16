// @koichiro file
// @spatial file
// @initcheck file
#include <cstdint>
#include <cstdio>

// @frees(owner)
static void release(std::int64_t* owner) noexcept {
  delete owner;
}

static void add(std::int64_t& counter, std::int64_t delta) noexcept {
  counter += delta;
}

static std::int64_t read_counter(const std::int64_t& counter) noexcept {
  return counter;
}

static std::int64_t sum_pair(std::int64_t a, std::int64_t b) {
  // @mem pair_sum { free: delete, owner: counter }
  auto* counter = new std::int64_t(a);
  add(*counter, b);
  const auto sum = read_counter(*counter);
  release(counter);
  return sum;
}

int main() {
  // @mem initial_sum { free: delete, owner: owner }
  auto* owner = new std::int64_t(10);
  add(*owner, 9);
  const auto first = read_counter(*owner);
  release(owner);
  std::printf("%lld\n", static_cast<long long>(first + sum_pair(11, 12)));
}
