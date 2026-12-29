package kir

import "github.com/puffball1567/pomeranian/internal/koichirochecks"

const cppPrelude = `// Code generated from KIR. DO NOT EDIT.
#include <bit>
#include <climits>
#include <cstddef>
#include <cstdint>
#include <limits>
#include <type_traits>
#include <utility>

static_assert(CHAR_BIT == 8, "KIR requires 8-bit bytes");

// Unsigned working storage prevents signed overflow and narrow integer
// promotion to int during multiplication. C++20 integral conversion restores
// the low bits at the declared width, including for signed results.
template <typename T>
using kir_work_t = std::common_type_t<unsigned, std::make_unsigned_t<T>>;

// @invalidates()
template <typename To, typename From>
static constexpr To kir_cast(From value) noexcept {
  return static_cast<To>(value);
}

template <typename To, typename From> static inline To kir_float_cast(From value) noexcept;

// Integer-only instantiations do not reference the optional floating prelude.
template <typename To, typename From> static inline To kir_numeric_cast(From value) noexcept {
  if constexpr (std::is_integral_v<To>) return kir_cast<To>(value);
  else return kir_float_cast<To>(value);
}

// @invalidates()
template <typename T> static constexpr T kir_add(T a, T b) noexcept { return static_cast<T>(kir_work_t<T>(a) + kir_work_t<T>(b)); }
// @invalidates()
template <typename T> static constexpr T kir_sub(T a, T b) noexcept { return static_cast<T>(kir_work_t<T>(a) - kir_work_t<T>(b)); }
// @invalidates()
template <typename T> static constexpr T kir_mul(T a, T b) noexcept { return static_cast<T>(kir_work_t<T>(a) * kir_work_t<T>(b)); }
// @invalidates()
template <typename T> static constexpr T kir_and(T a, T b) noexcept { return static_cast<T>(a & b); }
// @invalidates()
template <typename T> static constexpr T kir_or(T a, T b) noexcept { return static_cast<T>(a | b); }
// @invalidates()
template <typename T> static constexpr T kir_xor(T a, T b) noexcept { return static_cast<T>(a ^ b); }
// @invalidates()
template <typename T> static constexpr T kir_neg(T value) noexcept { return static_cast<T>(kir_work_t<T>(0) - kir_work_t<T>(value)); }
// @invalidates()
template <typename T> static constexpr T kir_not(T value) noexcept { return static_cast<T>(~value); }

// @invalidates()
extern "C" void __builtin_trap();
// @invalidates()
` + koichirochecks.TerminalPrimitive + `

// A zero divisor, and for int and wider signed types a quotient that is not
// representable (minimum / -1), are undefined in C++ ([expr.mul]/4) and stop
// the program. Narrower operands are divided after promotion to int, where
// the quotient is always representable.
// @invalidates()
template <typename T>
static inline void kir_check_division(T a, T b) noexcept {
  if (b == 0) kir_trap();
  if constexpr (std::is_signed_v<T> && sizeof(T) >= sizeof(int)) {
    if (a == std::numeric_limits<T>::min() && b == T(-1)) kir_trap();
  }
}

// @invalidates()
template <typename T, bool GoFixedWidth = false>
  requires std::is_integral_v<T>
static inline T kir_div(T a, T b) noexcept {
  if constexpr (GoFixedWidth && std::is_signed_v<T>) {
    if (b == T(-1)) return kir_neg(a);
  }
  kir_check_division(a, b);
  return T(a / b);
}

// @invalidates()
template <typename T, bool GoFixedWidth = false>
static inline T kir_rem(T a, T b) noexcept {
  if constexpr (GoFixedWidth && std::is_signed_v<T>) {
    if (b == T(-1)) return T(0);
  }
  kir_check_division(a, b);
  return T(a % b);
}

// Shifts on parameter types keep the generic helper contract: a negative
// count traps and an oversized count saturates.
// @invalidates()
template <typename C>
static constexpr std::uint64_t kir_shift_count(C count) noexcept {
  if constexpr (std::is_signed_v<C>) {
    if (count < 0) kir_trap();
  }
  return static_cast<std::uint64_t>(count);
}

// Concrete integer shifts use the C++ operator after promotion. A count
// that is negative or not less than the promoted width of T is undefined in
// C++ ([expr.shift]/1) and stops the program.
// @invalidates()
template <typename T, typename C>
static constexpr std::uint64_t kir_shift_operand_count(C raw_count) noexcept {
  const std::uint64_t count = kir_shift_count(raw_count);
  constexpr std::uint64_t promoted = sizeof(T) < sizeof(int) ? sizeof(int) * CHAR_BIT : sizeof(T) * CHAR_BIT;
  if (count >= promoted) kir_trap();
  return count;
}

// @invalidates()
template <typename T, typename C>
static constexpr T kir_shl(T value, C raw_count) noexcept {
  const std::uint64_t count = kir_shift_count(raw_count);
  constexpr std::uint64_t width = sizeof(T) * CHAR_BIT;
  if (count >= width) return T(0);
  return static_cast<T>(kir_work_t<T>(value) << count);
}

// @invalidates()
template <typename T, typename C>
static constexpr T kir_shr(T value, C raw_count) noexcept {
  const std::uint64_t count = kir_shift_count(raw_count);
  constexpr std::uint64_t width = sizeof(T) * CHAR_BIT;
  if constexpr (std::is_signed_v<T>) {
    return static_cast<T>(value >> (count < width ? count : width - 1));
  } else {
    return count < width ? static_cast<T>(value >> count) : T(0);
  }
}

`
