// @koichiro file
// @refcheck file
// @spatial file
// @initcheck file
#include <array>
#include <cstdint>
using Row = std::array<std::int64_t, 2>;
using Grid = std::array<Row, 2>;

// @invalidates()
static void replace(Grid* const dst, Grid src) {
  *dst = src;
  (*dst)[1][1] += 2;
}

// @invalidates()
static std::int64_t width(const std::array<std::int32_t, 0>& empty) {
  return static_cast<std::int64_t>(empty.size());
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  Grid values{{{1, 2}, {3, x}}};
  const auto before = values;
  auto* const ptr = &values;
  Row& bottom = (*ptr)[1];
  const auto n = width({});
  replace(ptr, Grid{{{3, 4}, {x + 5, static_cast<std::int64_t>(bits & 63)}}});
  ++bottom[0];
  return bottom[1] + before[1][1] * 3 + values[1][0] * 5 + n;
}
