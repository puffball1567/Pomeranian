package kir

const cppIntegerAlignmentPrelude = `
template <typename T>
static constexpr T kir_highest_power = static_cast<T>(std::numeric_limits<T>::max() / T{2} + T{1});

// @invalidates()
template <typename T>
static inline T kir_bit_ceil(T value) noexcept {
  if (value > kir_highest_power<T>) kir_trap();
  return std::bit_ceil(value);
}

template <typename R, int Mode, typename T>
static inline R kir_integer_alignment(T value, T alignment = T{}) noexcept {
  if constexpr (Mode == 0) {
    R result{};
    if (value > kir_highest_power<T>) return result;
    result.F0 = true;
    result.F1 = std::bit_ceil(value);
    return result;
  } else if constexpr (Mode == 3) {
    if (!std::has_single_bit(alignment)) return false;
    const T mask = static_cast<T>(alignment - T{1});
    return (value & mask) == 0;
  } else {
    R result{};
    if (!std::has_single_bit(alignment)) return result;
    const T mask = static_cast<T>(alignment - T{1});
    const T keep = static_cast<T>(~mask);
    if constexpr (Mode == 1) {
      if (value > std::numeric_limits<T>::max() - mask) return result;
      result.F1 = static_cast<T>((value + mask) & keep);
    } else {
      result.F1 = static_cast<T>(value & keep);
    }
    result.F0 = true;
    return result;
  }
}
`
