package kir

const cppIntegerNumberTheoryPrelude = `
template <typename T>
static inline std::make_unsigned_t<T> kir_integer_unsigned_magnitude(T value) noexcept {
  using U = std::make_unsigned_t<T>;
  const U bits = static_cast<U>(value);
  if constexpr (std::is_signed_v<T>) {
    if (value < 0) return static_cast<U>(U{0} - bits);
  }
  return bits;
}
template <typename R, int Mode, typename T>
static inline R kir_integer_number_theory(T left, T right) noexcept {
  using U = std::make_unsigned_t<T>;
  R result{};
  const U a = kir_integer_unsigned_magnitude(left);
  const U b = kir_integer_unsigned_magnitude(right);
  if constexpr (Mode == 2) {
    if (a == 0 || b == 0) { result.F0 = true; return result; }
  }
  U x = a, y = b;
  while (y != 0) {
    const U rest = static_cast<U>(x % y);
    x = y;
    y = rest;
  }
  const U maximum = static_cast<U>(std::numeric_limits<T>::max());
  U value = x;
  if constexpr (Mode == 2) {
    const U quotient = static_cast<U>(a / x);
    if (quotient > maximum / b) return result;
    value = static_cast<U>(quotient * b);
  }
  if (value > maximum) return result;
  result.F0 = true;
  result.F1 = static_cast<T>(value);
  return result;
}
`
