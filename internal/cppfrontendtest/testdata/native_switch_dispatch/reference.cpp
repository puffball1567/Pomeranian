// @koichiro file
#include "native_counter.hpp"

using native_fixture::Counter;

std::int64_t drain(Counter value) { return value.read(); }

std::int64_t choose(std::int64_t key, Counter first, Counter second) {
  if (!key) return first.read() + second.read() + 100 * native_fixture::live;
  if (key == drain(std::move(first))) return second.read() + 100 * native_fixture::live;
  if (key == drain(std::move(second))) return 11 + 100 * native_fixture::live;
  return 7 + 100 * native_fixture::live;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  const auto created = native_fixture::created;
  const auto released = native_fixture::released;
  const auto key = (bits & 1) ? -(x % 5) : x % 5;
  const auto value = choose(key, Counter(1), Counter(-2));
  return value * 1000 + (native_fixture::created - created) * 100
      + (native_fixture::released - released) * 10 + native_fixture::live;
}
