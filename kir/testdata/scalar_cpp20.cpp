// Compare fixed-width results with independent unsigned arithmetic. No native
// signed operation in the reference needs to overflow or shift past its width.
template <typename T>
static bool check_word(T value, T other, std::uint64_t count) {
  using U = std::make_unsigned_t<T>;
  constexpr auto width = sizeof(T) * CHAR_BIT;
  const auto a = static_cast<std::uint64_t>(value);
  const auto b = static_cast<std::uint64_t>(other);
  if (kir_cast<T>(a) != value || kir_cast<T>(other) != other) return false;
  if (kir_add(value, other) != static_cast<T>(a + b)) return false;
  if (kir_sub(value, other) != static_cast<T>(a - b)) return false;
  if (kir_mul(value, other) != static_cast<T>(a * b)) return false;
  if (kir_neg(value) != static_cast<T>(0 - a)) return false;
  if (kir_not(value) != static_cast<T>(~a)) return false;
  if (kir_and(value, other) != static_cast<T>(a & b)) return false;
  if (kir_or(value, other) != static_cast<T>(a | b)) return false;
  if (kir_xor(value, other) != static_cast<T>(a ^ b)) return false;
  const auto left = count < width ? static_cast<T>(a << count) : T(0);
  const auto mask = static_cast<std::uint64_t>(std::numeric_limits<U>::max());
  const auto bits = a & mask;
  auto right = count < width ? bits >> count : 0;
  if constexpr (std::is_signed_v<T>) {
    if (value < 0) right |= count < width ? mask ^ (mask >> count) : mask;
  }
  return kir_shl(value, count) == left && kir_shr(value, count) == static_cast<T>(right);
}

template <typename T>
static bool check_width() {
  constexpr auto width = sizeof(T) * CHAR_BIT;
  constexpr auto low = std::numeric_limits<T>::min();
  constexpr auto high = std::numeric_limits<T>::max();
  // Narrow operands divide after promotion to int, where low / -1 is
  // representable and converts back to low. For int and wider types the
  // quotient is not representable, which is undefined ([expr.mul]/4).
  if constexpr (std::is_signed_v<T> && sizeof(T) < sizeof(int)) {
    if (kir_div(low, T(-1)) != low || kir_rem(low, T(-1)) != 0) return false;
  }
  for (auto value : {low, T(-3), T(-1), T(0), T(1), T(3), high}) {
    for (auto other : {low, T(-1), T(0), T(1), high}) {
      for (std::uint64_t n = 0; n <= width + 1; ++n) {
        if (!check_word(value, other, n)) return false;
      }
      if (!check_word(value, other, UINT64_MAX)) return false;
    }
  }
  return true;
}

static_assert(kir_shr<std::int8_t>(-3, 1) == -2);
static_assert(kir_shr<std::int16_t>(-7, 16) == -1);
static_assert(kir_shr<std::uint32_t>(UINT32_MAX, 32) == 0);
static_assert(kir_shl<std::int64_t>(-1, 64) == 0);
static_assert(kir_cast<std::int8_t>(UINT64_MAX) == -1);

int main() {
  if (!check_width<std::int8_t>() || !check_width<std::uint8_t>()) return 1;
  if (!check_width<std::int16_t>() || !check_width<std::uint16_t>()) return 2;
  if (!check_width<std::int32_t>() || !check_width<std::uint32_t>()) return 3;
  if (!check_width<std::int64_t>() || !check_width<std::uint64_t>()) return 4;
  std::array<int, 3> values{1, 2, 3};
  const auto& view = values;
  if (kir_array_in_range(values, -1) || kir_array_in_range(view, UINT64_MAX)) return 5;
  if (kir_array_in_range(values, 3) || !kir_array_in_range(view, 2)) return 6;
  kir_array_at(values, 2) = 42;
  return kir_array_at(view, 2U) == 42 && kir_array_at(view, 0) == 1 ? 0 : 7;
}
