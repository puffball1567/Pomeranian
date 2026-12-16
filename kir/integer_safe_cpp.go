package kir

const cppIntegerSafePrelude = `
template <typename T>
static inline bool kir_integer_try_unary(T input, T& output, bool absolute) noexcept {
  if constexpr (std::is_signed_v<T>) {
    if (absolute && input >= 0) { output = input; return true; }
    if (input == std::numeric_limits<T>::min()) return false;
    output = static_cast<T>(-input);
    return true;
  } else {
    if (absolute || input == 0) { output = input; return true; }
    return false;
  }
}
template <typename R, int Mode, typename T>
static inline R kir_integer_safe(T left, T right = T{}) noexcept {
  if constexpr (Mode >= 4) {
    if constexpr (std::is_unsigned_v<T>) {
      return Mode == 5 ? left : T{};
    } else {
      if (left == std::numeric_limits<T>::min()) return std::numeric_limits<T>::max();
      return Mode == 5 && left >= 0 ? left : static_cast<T>(-left);
    }
  } else {
    R result{};
    if constexpr (Mode <= 1) {
      if (right == 0) return result;
      if constexpr (std::is_signed_v<T>) {
        if (left == std::numeric_limits<T>::min() && right == static_cast<T>(-1)) {
          if constexpr (Mode == 1) result.F0 = true;
          return result;
        }
      }
      if constexpr (Mode == 0) result.F1 = static_cast<T>(left / right);
      else result.F1 = static_cast<T>(left % right);
      result.F0 = true;
    } else {
      result.F0 = kir_integer_try_unary(left, result.F1, Mode == 3);
    }
    return result;
  }
}
`
