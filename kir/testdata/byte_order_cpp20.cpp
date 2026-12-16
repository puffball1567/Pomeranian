#include <initializer_list>

// Division extracts successive base-256 digits independently of host
// byte order, the width of intermediate shifts and native byte swaps.
template <typename T>
static bool check_bytes(T x) {
  using U = std::make_unsigned_t<T>;
  const auto little = kir_encode_bytes<T, false>(x);
  const auto big = kir_encode_bytes<T, true>(x);
  auto remaining = static_cast<std::uint64_t>(static_cast<U>(x));
  std::uint64_t reversed = 0;
  auto high = big.rbegin();
  for (auto byte : little) {
    const auto digit = remaining % 256;
    if (byte != digit || *high != digit) return false;
    ++high;
    remaining /= 256;
    reversed = reversed * 256 + digit;
  }
  return kir_decode_bytes<T, false>(little) == x &&
         kir_decode_bytes<T, true>(big) == x &&
         kir_decode_bytes<T, true>(little) == static_cast<T>(reversed) &&
         kir_decode_bytes<T, false>(big) == static_cast<T>(reversed);
}

template <typename T>
static bool check_width() {
  if constexpr (sizeof(T) <= 2) {
    for (std::uint32_t n = 0; n < (1U << (sizeof(T) * CHAR_BIT)); ++n)
      if (!check_bytes(static_cast<T>(n))) return false;
  } else {
    for (unsigned i = 0; i < sizeof(T) * CHAR_BIT; ++i) {
      const auto b = std::uint64_t{1} << i;
      for (auto n : {b - 1, b, b + 1, ~b, ~b + 1, ~b + 2})
        if (!check_bytes(static_cast<T>(n))) return false;
    }
  }
  return true;
}

int main() {
  return check_width<std::uint8_t>() && check_width<std::int8_t>() &&
         check_width<std::uint16_t>() && check_width<std::int16_t>() &&
         check_width<std::uint32_t>() && check_width<std::int32_t>() &&
         check_width<std::uint64_t>() && check_width<std::int64_t>() ? 0 : 1;
}
