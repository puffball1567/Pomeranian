// @koichiro file
// @spatial file
// @initcheck file
#include "pairs.h"
#include <algorithm>
#include <cstdint>
#include <iostream>
#include <limits>
#include <numeric>
#include <utility>
#include <type_traits>
#include <vector>

template<class T>
static std::vector<T> samples() {
  constexpr auto lo = std::numeric_limits<T>::min();
  constexpr auto hi = std::numeric_limits<T>::max();
  constexpr auto mid = std::midpoint(lo, hi);
  std::vector<T> values;
  if constexpr (sizeof(T) == 1) {
    for (int i = lo; i <= hi; ++i) values.push_back(static_cast<T>(i));
  } else {
    values = {lo, lo + 1, mid - 1, mid, mid + 1, hi - 1, hi, 0, 1, 2};
    if constexpr (std::is_signed_v<T>) {
      values.push_back(-1);
      values.push_back(-2);
    }
    for (unsigned bit : {7u, 8u, 15u, 16u, 31u, 32u, 63u}) {
      const auto edge = std::uint64_t{1} << bit;
      for (auto x : {edge - 1, edge, edge + 1}) {
        if (std::in_range<T>(x)) values.push_back(static_cast<T>(x));
      }
    }
  }
  std::sort(values.begin(), values.end());
  values.erase(std::unique(values.begin(), values.end()), values.end());
  return values;
}

template<class A, class B>
static bool check(std::int64_t (*predicates)(A, B), std::uint64_t& count) {
  const auto left = samples<A>();
  const auto right = samples<B>();
  for (auto a : left) {
    for (auto b : right) {
      const auto expected = std::cmp_equal(a, b) | (std::cmp_not_equal(a, b) << 1)
          | (std::cmp_less(a, b) << 2) | (std::cmp_less_equal(a, b) << 3)
          | (std::cmp_greater(a, b) << 4) | (std::cmp_greater_equal(a, b) << 5)
          | (std::in_range<B>(a) << 6) | (std::in_range<A>(b) << 7);
      const auto got = predicates(a, b);
      if (expected != got) {
        std::cerr << +a << " vs " << +b << " expected " << expected << " got " << got << '\n';
        return false;
      }
      ++count;
    }
  }
  return !left.empty() && !right.empty();
}

int main() {
  std::uint64_t count = 0;
#include "cases.inc"
  std::cout << count << '\n';
}
