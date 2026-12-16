#include <initializer_list>

template <typename T>
struct Checked {
  bool ok;
  T value;
};

template <typename T, typename Check>
static bool visit_values(Check check) {
  if constexpr (sizeof(T) <= 2) {
    for (std::uint32_t x = 0; x < (1U << (sizeof(T) * CHAR_BIT)); ++x) {
      if (!check(static_cast<T>(x))) return false;
    }
  } else {
    for (unsigned i = 0; i < sizeof(T) * CHAR_BIT; ++i) {
      const std::uint64_t b = std::uint64_t{1} << i;
      for (auto x : {b - 1, b, b + 1, ~b, ~b + 1, ~b + 2}) {
        if (!check(static_cast<T>(x))) return false;
      }
    }
  }
  return true;
}

template <typename To, typename From>
static bool conversion_matches(From x, To saturated, Checked<To> converted) {
  const To low = std::numeric_limits<To>::lowest();
  const To high = std::numeric_limits<To>::max();
  if (std::cmp_less(x, low) || std::cmp_greater(x, high)) {
    const auto limit = std::cmp_less(x, low) ? low : high;
    return saturated == limit && !converted.ok && converted.value == 0;
  }
  return std::cmp_equal(x, saturated) && converted.ok && converted.value == saturated;
}

template <typename T>
static bool alignment_matches(T x, T a, Checked<T> up, Checked<T> down) {
  if (!a || (a & (a - 1)) != 0)
    return !up.ok && up.value == 0 && !down.ok && down.value == 0;
  const auto rest = x % a;
  const auto delta = rest ? a - rest : T{};
  const bool fits = delta <= std::numeric_limits<T>::max() - x;
  return down.ok && down.value == x - rest &&
         up.ok == fits && up.value == (fits ? x + delta : T{});
}

template <typename T>
static bool ceiling_matches(T x, Checked<T> checked) {
  const unsigned shift = x ? std::bit_width(static_cast<T>(x - 1)) : 0;
  if (shift == sizeof(T) * CHAR_BIT) return !checked.ok && checked.value == 0;
  const auto expected = static_cast<T>(std::uint64_t{1} << shift);
  return checked.ok && checked.value == expected && kir_bit_ceil(x) == expected;
}
