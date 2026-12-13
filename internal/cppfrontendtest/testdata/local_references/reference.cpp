// @koichiro file
// @refcheck file
#include <bit>
#include <cmath>
#include <cstdint>
#include <utility>

static std::int64_t update(std::int64_t input) {
  std::int64_t& ref = input;
  const auto before = ref;
  const std::int64_t& view = input;
  ref += 2;
  std::int64_t& other = ref;
  other *= 2;
  return before + view;
}

std::int64_t evaluate(std::int64_t x, std::uint64_t bits) {
  auto value = x;
  const auto& view = value;
  auto&& changed = std::move(value);
  changed += 5;
  const auto snapshot = view;
  for (int i = 0; i < 3; ++i) {
    auto& edit = value;
    if (i == 1) { --edit; continue; }
    edit += i;
  }
  {
    auto value = snapshot;
    auto& edit = value;
    edit += 3;
    changed += edit;
  }
  auto mask = bits;
  auto& ref_mask = mask;
  ref_mask ^= 1;
  bool flag = false;
  bool& ref_flag = flag;
  ref_flag = view > 0;
  double scalar = std::bit_cast<double>(bits);
  const double& observed = scalar;
  scalar = -scalar;
  return update(view) + snapshot * 17 + value + static_cast<std::int64_t>(mask & 3)
      + (flag ? 1000 : 0) + (std::signbit(observed) ? 10000 : 0);
}
